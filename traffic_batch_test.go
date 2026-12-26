package zabbix_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/gatework/go-zabbix"
)

type metricRPC struct {
	ID     int64
	Method string
	Params struct {
		GroupIDs    []zabbix.HostGroupID
		EventIDs    []zabbix.EventID
		TriggerIDs  []zabbix.TriggerID
		ObjectIDs   []string
		Recent      *bool
		SelectItems []string
		HostIDs     []string
		ItemIDs     []string
		Search      map[string]string
		SearchByAny bool
		Limit       int
		TimeFrom    int64 `json:"time_from"`
		TimeTill    int64 `json:"time_till"`
	}
}

// Use an in-memory HTTP transport for deterministic cancellation tests.
type metricTransport func(ctx context.Context, rpc metricRPC) any

func (respond metricTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	var rpc metricRPC
	if err := json.NewDecoder(r.Body).Decode(&rpc); err != nil {
		return nil, err
	}
	result := respond(r.Context(), rpc)
	if err, ok := result.(error); ok {
		return nil, err
	}
	w := httptest.NewRecorder()
	if err := json.NewEncoder(w).Encode(map[string]any{"id": rpc.ID, "jsonrpc": "2.0", "result": result}); err != nil {
		return nil, err
	}
	return w.Result(), nil
}

func newMetricClient(t *testing.T, respond metricTransport) *zabbix.Client {
	t.Helper()
	client, err := zabbix.New("https://example.invalid/api_jsonrpc.php", zabbix.Version74,
		zabbix.WithHTTPClient(&http.Client{Transport: respond}),
		zabbix.WithAPIToken("fixture-token"),
	)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func rateItem(hostID, itemID string) zabbix.Item {
	return zabbix.Item{
		HostID: zabbix.HostID(hostID), ItemID: zabbix.ItemID(itemID), Name: "rate", Key: "net.if.in", Units: "Bps",
		ValueType: "3", Status: "0", State: "0", LastClock: "3600", LastValue: "2",
	}
}

func TestMetrics_TrafficBatch(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		calls.Add(1)
		switch rpc.Method {
		case "host.get":
			if slices.Equal(rpc.Params.HostIDs, []string{"1"}) {
				return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
			}
			if !slices.Equal(rpc.Params.HostIDs, []string{"1", "2"}) {
				t.Errorf("host IDs = %v", rpc.Params.HostIDs)
			}
			return []zabbix.Host{{HostID: "2", Status: "0", MaintenanceStatus: "0"}, {HostID: "1", Status: "0", MaintenanceStatus: "0"}}
		case "item.get":
			if slices.Equal(rpc.Params.ItemIDs, []string{"10"}) {
				return []zabbix.Item{rateItem("1", "10")}
			}
			if !slices.Equal(rpc.Params.ItemIDs, []string{"10", "11", "20", "21"}) {
				t.Errorf("item IDs = %v", rpc.Params.ItemIDs)
			}
			return []zabbix.Item{rateItem("2", "21"), rateItem("1", "11"), rateItem("2", "20"), rateItem("1", "10")}
		case "history.get", "trend.get":
			if len(rpc.Params.ItemIDs) != 1 || rpc.Params.TimeFrom != 3600 || rpc.Params.TimeTill != 3650 {
				return errors.New("unexpected sampling window")
			}
			id := rpc.Params.ItemIDs[0]
			if rpc.Method == "trend.get" && rpc.Params.Limit == 201 {
				return []zabbix.Trend{{ItemID: zabbix.ItemID(id), Clock: "3600", Num: "3", ValueAvg: "1", ValueMax: id}}
			}
			if rpc.Method == "history.get" && rpc.Params.Limit == 12001 {
				return []zabbix.HistoryValue{{ItemID: zabbix.ItemID(id), Clock: "3600", Value: id}}
			}
		}
		return errors.New("unexpected RPC")
	})
	queries := []zabbix.TrafficQuery{
		{HostID: "1", ItemID: "10", From: 3600, Till: 3650},
		{HostID: "1", ItemID: "11", From: 3600, Till: 3650, UseTrends: true},
		{HostID: "2", ItemID: "20", From: 3600, Till: 3650},
		{HostID: "2", ItemID: "21", From: 3600, Till: 3650, UseTrends: true},
	}
	queries = append(queries, queries[0])
	results, err := client.Metrics().TrafficBatch(t.Context(), queries)
	if err != nil || len(results) != len(queries) || calls.Load() != 6 {
		t.Fatalf("series=%d calls=%d err=%v", len(results), calls.Load(), err)
	}
	for i, result := range results {
		series := result.Series
		peak, _ := strconv.Atoi(string(queries[i].ItemID))
		if result.Err != nil || series.Item.ID != queries[i].ItemID || series.Host.ID != queries[i].HostID ||
			series.SampleCount != 1 || series.Partial || series.PeakBPS == nil || *series.PeakBPS != float64(peak)*8 ||
			series.CurrentBPS == nil || *series.CurrentBPS != 16 || series.LastSampleAt == nil ||
			len(series.Points) != 1 || series.Points[0].BPS == nil {
			t.Fatalf("series %d = %+v", i, result)
		}
	}
	a, b := results[0].Series, results[4].Series
	if !reflect.DeepEqual(a, b) || a.CurrentBPS == b.CurrentBPS || a.LastSampleAt == b.LastSampleAt ||
		a.PeakBPS == b.PeakBPS || &a.Points[0] == &b.Points[0] || a.Points[0].BPS == b.Points[0].BPS {
		t.Fatal("duplicate query results differ or share mutable data")
	}
	one, err := client.Metrics().Traffic(t.Context(), queries[0])
	if err != nil || !reflect.DeepEqual(one, a) || calls.Load() != 9 {
		t.Fatalf("single read changed or reused a previous request: %+v, %v (%d calls)", one, err, calls.Load())
	}
}

func TestMetrics_TrafficBatchIsolatesFailures(t *testing.T) {
	t.Parallel()
	sampleErr := errors.New("sample failed")
	var samples atomic.Int32
	client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		switch rpc.Method {
		case "host.get":
			return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
		case "item.get":
			if !slices.Equal(rpc.Params.ItemIDs, []string{"10", "11", "12", "13", "14", "15", "16"}) {
				t.Errorf("invalid query or invisible host escaped: %v", rpc.Params.ItemIDs)
			}
			bad := rateItem("1", "12")
			bad.State = "1"
			return []zabbix.Item{
				rateItem("1", "10"), rateItem("2", "11"), bad, rateItem("1", "13"),
				rateItem("1", "14"), rateItem("1", "14"), rateItem("1", "16"),
			}
		case "history.get":
			samples.Add(1)
			switch rpc.Params.ItemIDs[0] {
			case "10":
				return []zabbix.HistoryValue{{ItemID: "10", Clock: "3600", Value: "0"}}
			case "13":
				return sampleErr
			case "16":
				return []zabbix.HistoryValue{{ItemID: "10", Clock: "3600", Value: "100"}}
			}
		}
		return errors.New("unexpected RPC")
	})
	var queries []zabbix.TrafficQuery
	for _, id := range []string{"10", "11", "12", "13", "14", "15", "16", "invalid"} {
		queries = append(queries, zabbix.TrafficQuery{HostID: "1", ItemID: zabbix.ItemID(id), From: 3600, Till: 3650})
	}
	queries = append(queries,
		zabbix.TrafficQuery{HostID: "2", ItemID: "99", Till: 3650},
		zabbix.TrafficQuery{HostID: "1", ItemID: "98", From: 2, Till: 1},
	)
	results, err := client.Metrics().TrafficBatch(t.Context(), queries)
	if err != nil || len(results) != len(queries) || samples.Load() != 3 {
		t.Fatalf("series=%d samples=%d err=%v", len(results), samples.Load(), err)
	}
	unavailable := zabbix.MetricErrorUnavailable
	for i, want := range []error{
		nil, unavailable, unavailable, sampleErr, unavailable, unavailable, zabbix.MetricErrorInvalidData,
		zabbix.MetricErrorInvalidQuery, unavailable, zabbix.MetricErrorInvalidQuery,
	} {
		if !errors.Is(results[i].Err, want) || results[i].Series.Points == nil {
			t.Errorf("result[%d] = %+v, want %v", i, results[i], want)
		}
	}
	if results[0].Series.PeakBPS == nil || *results[0].Series.PeakBPS != 0 || results[3].Series.CurrentBPS == nil {
		t.Fatal("lost observed zero or validated metadata after sample failure")
	}
}

func TestMetrics_TrafficBatchLimits(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	m := newMetricClient(t, func(context.Context, metricRPC) any {
		calls.Add(1)
		return nil
	}).Metrics()
	results, err := m.TrafficBatch(t.Context(), nil)
	if err != nil || results == nil || len(results) != 0 {
		t.Fatalf("empty batch = %+v, %v", results, err)
	}
	if _, err := m.TrafficBatch(t.Context(), make([]zabbix.TrafficQuery, 65)); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
		t.Fatalf("oversized batch = %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := m.TrafficBatch(ctx, []zabbix.TrafficQuery{{HostID: "1", ItemID: "10"}}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled batch = %v", err)
	}
	if _, err := (zabbix.Metrics{}).TrafficBatch(t.Context(), nil); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
		t.Fatalf("zero handle = %v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("unexpected calls = %d", calls.Load())
	}
}

func TestMetrics_TrafficBatchCancelsWorkers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		want error
	}{
		{"caller cancellation", context.Canceled},
		{"credential change", zabbix.AuthenticationErrorStateChanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			testTrafficBatchCancellation(t, tc.want)
		})
	}
}

func testTrafficBatchCancellation(t *testing.T, want error) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		var queries []zabbix.TrafficQuery
		var items []zabbix.Item
		for i := range 64 {
			id := strconv.Itoa(i + 1)
			queries = append(queries, zabbix.TrafficQuery{HostID: "1", ItemID: zabbix.ItemID(id), Till: 3600})
			items = append(items, rateItem("1", id))
		}
		var active, samples atomic.Int32
		firstResponse := make(chan struct{})
		client := newMetricClient(t, func(ctx context.Context, rpc metricRPC) any {
			switch rpc.Method {
			case "host.get":
				return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
			case "item.get":
				return items
			}
			n := samples.Add(1)
			active.Add(1)
			defer active.Add(-1)
			if n == 1 && errors.Is(want, zabbix.AuthenticationErrorStateChanged) {
				// Only this worker gets a response. It must cancel its
				// siblings once it detects the changed generation.
				<-firstResponse
				return []zabbix.HistoryValue{}
			}
			<-ctx.Done()
			return ctx.Err()
		})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan error, 1)
		go func() {
			results, err := client.Metrics().TrafficBatch(ctx, queries)
			if results != nil || active.Load() != 0 {
				t.Error("batch returned partial results or left workers running")
			}
			done <- err
		}()
		synctest.Wait()
		if active.Load() != 4 {
			t.Errorf("concurrent sample calls = %d, want 4", active.Load())
		}
		if errors.Is(want, zabbix.AuthenticationErrorStateChanged) {
			client.ClearCredentials()
			close(firstResponse)
		} else {
			cancel()
		}
		if err := <-done; !errors.Is(err, want) || samples.Load() != 4 {
			t.Fatalf("batch termination = %v, samples = %d", err, samples.Load())
		}
	})
}

func TestMetrics_TrafficBatchSharedFailure(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"host.get", "item.get"} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			want := errors.New("shared lookup failed")
			client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				if rpc.Method == method {
					return want
				}
				if rpc.Method == "host.get" {
					return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
				}
				t.Errorf("unexpected RPC after lookup failure: %s", rpc.Method)
				return nil
			})
			got, err := client.Metrics().TrafficBatch(t.Context(), []zabbix.TrafficQuery{{HostID: "1", ItemID: "10"}})
			if got != nil || !errors.Is(err, want) {
				t.Fatalf("shared lookup failure = %+v, %v", got, err)
			}
		})
	}
}

func TestMetrics_TrafficCredentialChangesDiscardResults(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		call, changeAt string
	}{
		{"traffic", "host.get"},
		{"read", "item.get"},
		{"read", "history.get"},
		{"batch", "host.get"},
		{"batch", "item.get"},
		{"batch", "history.get"},
	} {
		t.Run(tc.call+"/"+tc.changeAt, func(t *testing.T) {
			t.Parallel()
			var client *zabbix.Client
			var changed atomic.Bool
			client = newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				if changed.Load() {
					t.Error("sent a request with replacement credentials")
				}
				if rpc.Method == tc.changeAt {
					client.ClearCredentials()
					changed.Store(true)
				}
				switch rpc.Method {
				case "host.get":
					return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
				case "item.get":
					return []zabbix.Item{rateItem("1", "10")}
				default:
					return []zabbix.HistoryValue{{ItemID: "10", Clock: "3600", Value: "7"}}
				}
			})
			query := zabbix.TrafficQuery{HostID: "1", ItemID: "10", Till: 3600}
			m := client.Metrics()
			var err error
			var series zabbix.TrafficSeries
			switch tc.call {
			case "traffic":
				series, err = m.Traffic(t.Context(), query)
			case "read":
				series, err = zabbix.ReadTraffic(t.Context(), &m, query)
			case "batch":
				var results []zabbix.TrafficResult
				results, err = m.TrafficBatch(t.Context(), []zabbix.TrafficQuery{query})
				if results != nil {
					t.Fatalf("mixed-generation batch = %+v", results)
				}
			}
			if !errors.Is(err, zabbix.AuthenticationErrorStateChanged) || series.Item.ID != "" || series.PeakBPS != nil {
				t.Fatalf("result after credential change = %+v, %v", series, err)
			}
		})
	}
}

func TestMetrics_TrafficBatchDistinguishesWindowsAndModes(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		calls.Add(1)
		switch rpc.Method {
		case "host.get":
			return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
		case "item.get":
			if !slices.Equal(rpc.Params.ItemIDs, []string{"10"}) {
				t.Errorf("metadata lookup failed to deduplicate item IDs: %v", rpc.Params.ItemIDs)
			}
			return []zabbix.Item{rateItem("1", "10")}
		case "trend.get":
			return []zabbix.Trend{{ItemID: "10", Clock: "3600", Num: "5", ValueAvg: "2", ValueMax: "4"}}
		default:
			value := strconv.FormatInt(rpc.Params.TimeTill, 10)
			return []zabbix.HistoryValue{{ItemID: "10", Clock: value, Value: value}}
		}
	}).Metrics()
	results, err := m.TrafficBatch(t.Context(), []zabbix.TrafficQuery{
		{HostID: "1", ItemID: "10", Till: 3600},
		{HostID: "1", ItemID: "10", From: 3600, Till: 7199, UseTrends: true},
		{HostID: "1", ItemID: "10", Till: 7200},
	})
	if err != nil || len(results) != 3 || calls.Load() != 5 {
		t.Fatalf("series=%d calls=%d err=%v", len(results), calls.Load(), err)
	}
	for i, want := range []float64{3600 * 8, 4 * 8, 7200 * 8} {
		if peak := results[i].Series.PeakBPS; peak == nil || *peak != want {
			t.Fatalf("series %d peak: %+v", i, results[i])
		}
	}
}
