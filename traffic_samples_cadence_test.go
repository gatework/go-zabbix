package zabbix_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestMetrics_TrafficMedianCadence(t *testing.T) {
	t.Parallel()
	// Positive intervals of 60, 60, 301 and the final gap give a median of
	// 180.5 s. A gap of 541 s fits three periods, but 542 s does not.
	for _, tc := range []struct {
		name            string
		gap             int64
		trends, missing bool
	}{
		{"boundary", 541, false, false},
		{"gap", 542, false, true},
		{"trend boundary", 541, true, false},
		{"trend gap", 542, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			q := zabbix.TrafficQuery{HostID: "1", ItemID: "10", Till: 421 + tc.gap, UseTrends: tc.trends}
			if tc.trends {
				q.Till += 3600
			}
			m := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				switch rpc.Method {
				case "host.get":
					return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
				case "item.get":
					return []zabbix.Item{rateItem("1", "10")}
				case "trend.get":
					return []zabbix.Trend{{ItemID: "10", Clock: "0", Num: "60", ValueAvg: "1", ValueMax: "2"}}
				case "history.get":
					clocks := []int64{0, 60, 120, 421, 421 + tc.gap}
					if tc.trends {
						clocks = append(clocks, 60)
					} else {
						slices.Reverse(clocks)
					}
					rows := make([]zabbix.HistoryValue, len(clocks))
					for i, v := range clocks {
						rows[i] = zabbix.HistoryValue{ItemID: "10", Clock: strconv.FormatInt(rpc.Params.TimeFrom+v, 10), Value: "1"}
					}
					return rows
				}
				return errors.New("unexpected operation")
			}).Metrics()
			got, err := m.Traffic(t.Context(), q)
			if err != nil || got.Missing != tc.missing || got.Partial != tc.missing || got.Truncated || got.Invalid {
				t.Fatalf("missing = %t, partial = %t, err = %v", got.Missing, got.Partial, err)
			}
			if !tc.trends && slices.ContainsFunc(got.Points, func(p zabbix.TrafficPoint) bool { return p.BPS == nil }) != tc.missing {
				t.Fatalf("incorrect history gap marker: %v", got.Points)
			}
		})
	}
}
