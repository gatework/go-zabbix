package zabbix

import (
	"context"
	"errors"
	"slices"
	"sync"
)

const (
	trafficBatchLimit = 64
	trafficWorkers    = 4
)

// TrafficResult holds one input's independently owned series and any error
// specific to it. Always check Err before using the series.
type TrafficResult struct {
	Series TrafficSeries
	Err    error `json:"-"`
}

// TrafficBatch reads up to 64 queries in input order. It resolves the visible
// hosts and items once and samples up to four distinct series concurrently.
// Identical queries share a read but never share mutable series data.
//
// Invalid queries, unavailable bindings and sample failures set the respective
// result's Err. Shared lookup failures, cancellation and credential changes
// discard all results. An empty batch succeeds without network I/O.
func (m Metrics) TrafficBatch(ctx context.Context, queries []TrafficQuery) ([]TrafficResult, error) {
	if len(queries) > trafficBatchLimit {
		return nil, MetricErrorInvalidQuery
	}
	if err := m.check(ctx); err != nil {
		return nil, err
	}
	ctx = m.client.bindCredentials(ctx)
	jobs := trafficJobs(queries)
	if err := m.bindBatch(ctx, jobs); err != nil {
		return nil, err
	}
	if err := m.sampleBatch(ctx, jobs); err != nil {
		return nil, err
	}
	results := make([]TrafficResult, len(queries))
	for _, job := range jobs {
		results[job.slots[0]] = job.result
		for _, slot := range job.slots[1:] {
			results[slot] = TrafficResult{Series: job.result.Series.clone(), Err: job.result.Err}
		}
	}
	if err := m.check(ctx); err != nil {
		return nil, err
	}
	return results, nil
}

// A job is private to one batch. Only its assigned worker writes its result.
type trafficJob struct {
	query  TrafficQuery
	slots  []int
	result TrafficResult
}

func trafficJobs(queries []TrafficQuery) []trafficJob {
	jobs := make([]trafficJob, 0, len(queries))
	seen := make(map[TrafficQuery]int, len(queries))
	for slot, query := range queries {
		if index, found := seen[query]; found {
			jobs[index].slots = append(jobs[index].slots, slot)
			continue
		}
		job := trafficJob{query: query, slots: []int{slot}}
		if !query.valid() {
			job.result = TrafficResult{Series: emptySeries(), Err: MetricErrorInvalidQuery}
		}
		seen[query] = len(jobs)
		jobs = append(jobs, job)
	}
	return jobs
}

func (m Metrics) bindBatch(ctx context.Context, jobs []trafficJob) error {
	hostIDs := pendingIDs(jobs, func(q TrafficQuery) string { return q.HostID })
	if len(hostIDs) == 0 {
		return nil
	}
	rows, err := m.hostsByID(ctx, hostIDs)
	if err != nil {
		return err
	}
	hosts := make(map[string]MonitoredHost, len(hostIDs))
	for _, row := range rows {
		host, ok := monitoredHost(row)
		if _, duplicate := hosts[row.HostID]; !ok || duplicate {
			// An ambiguous identity must never be used to authorize a sample.
			host = MonitoredHost{}
		}
		hosts[row.HostID] = host
	}
	for i := range jobs {
		job := &jobs[i]
		if job.result.Err == nil && hosts[job.query.HostID].ID == "" {
			job.result = TrafficResult{Series: emptySeries(), Err: MetricErrorUnavailable}
		}
	}

	itemIDs := pendingIDs(jobs, func(q TrafficQuery) string { return q.ItemID })
	if len(itemIDs) == 0 {
		return nil
	}
	items, err := m.itemsByID(ctx, itemIDs)
	if err != nil {
		return err
	}
	index := make(map[string]MonitoredItem, len(itemIDs))
	for _, row := range items {
		item := monitoredItem(row)
		if _, duplicate := index[item.ID]; duplicate || !validMonitoredItem(item) {
			item = MonitoredItem{}
		}
		index[row.ItemID] = item
	}
	for i := range jobs {
		job := &jobs[i]
		if job.result.Err == nil {
			q := job.query
			job.result.Series, job.result.Err = bindSeries(q, hosts[q.HostID], index[q.ItemID])
		}
	}
	return nil
}

func pendingIDs(jobs []trafficJob, idFor func(TrafficQuery) string) []string {
	seen := make(map[string]struct{}, len(jobs))
	ids := make([]string, 0, len(jobs))
	for _, job := range jobs {
		if job.result.Err != nil {
			continue
		}
		id := idFor(job.query)
		if _, found := seen[id]; !found {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return ids
}

func (m Metrics) sampleBatch(ctx context.Context, jobs []trafficJob) error {
	pending := make(chan *trafficJob, len(jobs))
	for i := range jobs {
		if jobs[i].result.Err == nil {
			pending <- &jobs[i]
		}
	}
	close(pending)

	// Each RPC keeps its own probe. A single global history limit could hide
	// every observation for a quieter item.
	work, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var workers sync.WaitGroup
	for range min(len(pending), trafficWorkers) {
		workers.Go(func() {
			for job := range pending {
				if work.Err() != nil {
					return
				}
				job.result.Err = job.result.Series.readSamples(work, m, job.query)
				if errors.Is(job.result.Err, AuthenticationErrorStateChanged) {
					cancel(job.result.Err)
					return
				}
			}
		})
	}
	workers.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	return context.Cause(work)
}

func (s *TrafficSeries) clone() TrafficSeries {
	out := *s
	out.Points = slices.Clone(s.Points)
	for i := range out.Points {
		out.Points[i].BPS = cloneObservation(out.Points[i].BPS)
	}
	out.CurrentBPS = cloneObservation(s.CurrentBPS)
	out.PeakBPS = cloneObservation(s.PeakBPS)
	out.LastSampleAt = cloneObservation(s.LastSampleAt)
	return out
}

func cloneObservation[T float64 | int64](value *T) *T {
	if value == nil {
		return nil
	}
	return new(*value)
}
