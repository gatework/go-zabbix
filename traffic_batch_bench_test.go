package zabbix_test

import (
	"sync/atomic"
	"testing"

	"github.com/gatework/go-zabbix"
)

func BenchmarkTrafficBatch(b *testing.B) {
	for _, mode := range []string{"single", "batch"} {
		b.Run(mode, func(b *testing.B) {
			var calls atomic.Int32
			c := exampleProvider(&calls)
			defer c.CloseIdleConnections()
			metrics := c.Metrics()
			queries := []zabbix.TrafficQuery{
				{HostID: "1", ItemID: "10", From: 3600, Till: 3660},
				{HostID: "1", ItemID: "11", From: 3600, Till: 3660},
				{HostID: "2", ItemID: "20", From: 3600, Till: 3660},
				{HostID: "2", ItemID: "21", From: 3600, Till: 3660},
			}
			b.ReportAllocs()
			for b.Loop() {
				if mode == "single" {
					for _, q := range queries {
						if _, err := metrics.Traffic(b.Context(), q); err != nil {
							b.Fatal(err)
						}
					}
					continue
				}
				results, err := metrics.TrafficBatch(b.Context(), queries)
				if err != nil || len(results) != 4 {
					b.Fatal("incomplete batch", err)
				}
				for _, r := range results {
					if r.Err != nil {
						b.Fatal(r.Err)
					}
				}
			}
			b.ReportMetric(float64(calls.Load())/float64(b.N), "RPC/op")
		})
	}
}
