//go:build integration

package zabbix

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Seed complete hours in the disposable PostgreSQL fixture. Zabbix has no
// trend-write API and an hourly aggregation boundary would make this test flaky.
func seedFixtureTrends(t *testing.T, ctx context.Context, queries []TrafficQuery) {
	t.Helper()
	project := os.Getenv("ZABBIX_FIXTURE_PROJECT")
	if !regexp.MustCompile(`^go-zabbix-it-[0-9]+-[0-9]+$`).MatchString(project) {
		t.Fatal("trend fixtures require the disposable integration script")
	}
	var sql strings.Builder
	sql.WriteString("BEGIN;\n")
	for i, q := range queries {
		if !positiveDecimalID(q.ItemID) {
			t.Fatal("invalid fixture item id")
		}
		fmt.Fprintf(&sql, "INSERT INTO trends_uint (itemid,clock,num,value_min,value_avg,value_max) VALUES (%s,%d,3,1,%d,%d);\n", q.ItemID, q.From, i+10, i+20)
	}
	sql.WriteString("COMMIT;\n")
	cmd := exec.CommandContext(ctx, "docker", "compose", "-p", project, "exec", "-T", "postgresql-server", "psql", "-X", "-v", "ON_ERROR_STOP=1", "-U", "zabbix", "-d", "zabbix")
	cmd.Stdin = strings.NewReader(sql.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("seed disposable trends: %v, %s", err, out)
	}
}

func TestIntegrationTrafficBatch(t *testing.T) {
	c, ctx := loginClient(t)
	clock := time.Now().UTC().Truncate(time.Hour).Add(-2 * time.Hour).Unix()
	queries := make([]TrafficQuery, 0, 4)
	for range 2 {
		host, _, _ := integrationHost(t, c, ctx)
		receipt, err := c.Item().Create(ctx,
			ItemCreateParams{HostID: host, Name: "Uplink traffic", Key: "sdk.in", Type: 2, ValueType: ItemValueTypeUnsigned, Units: new("bps")},
			ItemCreateParams{HostID: host, Name: "Outbound", Key: "sdk.uplink.out", Type: 2, ValueType: ItemValueTypeUnsigned, Units: new("Bps")},
			ItemCreateParams{HostID: host, Name: "Uplink packets", Key: "sdk.packets", Type: 2, ValueType: ItemValueTypeUnsigned, Units: new("pps")},
		)
		integrationCheck(t, err)
		ids := receipt.IDs()
		if len(ids) != 3 {
			t.Fatalf("unexpected traffic item count %d", len(ids))
		}
		bindings, err := c.Metrics().ResolveRateBindings(ctx, []RateBinding{{HostID: host, ItemID: ids[0]}, {HostID: host, ItemID: ids[2]}})
		integrationCheck(t, err)
		if len(bindings) != 2 || bindings[0].Err != nil || !bindings[0].Sampleable || bindings[0].Item.ID != ids[0] || !errors.Is(bindings[1].Err, MetricErrorUnavailable) {
			t.Fatal("unexpected rate binding")
		}
		list, err := c.Metrics().Items(ctx, host, "uplink")
		integrationCheck(t, err)
		if list.HasMore || len(list.Items) != 2 || list.Items[0].ID != ids[1] || list.Items[1].ID != ids[0] {
			t.Fatalf("traffic name/key search = %+v", list)
		}
		for _, id := range ids[:2] {
			queries = append(queries, TrafficQuery{HostID: host, ItemID: id, From: clock, Till: clock + 3599, UseTrends: true})
		}
	}
	seedFixtureTrends(t, ctx, queries)
	before := c.id.Load()
	results, err := c.Metrics().TrafficBatch(ctx, queries)
	integrationCheck(t, err)
	if n := c.id.Load() - before; n != 6 || len(results) != 4 {
		t.Fatalf("got %d series in %d requests", len(results), n)
	}
	for i, r := range results {
		integrationCheck(t, r.Err)
		series := r.Series
		scale := float64(1)
		if i%2 == 1 {
			scale = 8
		}
		if series.Item.ID != queries[i].ItemID || series.Host.ID != queries[i].HostID || series.SampleCount != 1 || series.Partial || series.PeakBPS == nil || *series.PeakBPS != float64(i+20)*scale || len(series.Points) != 1 || series.Points[0].BPS == nil || *series.Points[0].BPS != float64(i+10)*scale {
			t.Fatalf("unexpected trend at index %d: %+v", i, series)
		}
	}

	// A deleted binding in the middle must not shift or hide the other curves.
	const removed = 1
	_, err = c.Item().Delete(ctx, queries[removed].ItemID)
	integrationCheck(t, err)
	before = c.id.Load()
	results, err = c.Metrics().TrafficBatch(ctx, queries)
	integrationCheck(t, err)
	if n := c.id.Load() - before; n != 5 || len(results) != len(queries) {
		t.Fatalf("after deletion got %d results in %d requests", len(results), n)
	}
	for i, result := range results {
		if i == removed {
			if !errors.Is(result.Err, MetricErrorUnavailable) || len(result.Series.Points) != 0 {
				t.Fatalf("deleted binding returned %d points, err %v", len(result.Series.Points), result.Err)
			}
			continue
		}
		integrationCheck(t, result.Err)
		if result.Series.Item.ID != queries[i].ItemID || result.Series.SampleCount != 1 {
			t.Fatalf("lost or misplaced series at index %d", i)
		}
	}
}
