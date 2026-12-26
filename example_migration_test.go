package zabbix_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gatework/go-zabbix"
)

// Model the circuit service's interface after migrating to resource IDs.
// Callers can inject client.Metrics() directly.
type circuitMetrics interface {
	Hosts(ctx context.Context, keyword string) (zabbix.MonitoredHostList, error)
	Items(ctx context.Context, hostID zabbix.HostID, keyword string) (zabbix.MonitoredItemList, error)
	Item(ctx context.Context, id zabbix.ItemID) (zabbix.MonitoredItem, error)
	Traffic(ctx context.Context, q zabbix.TrafficQuery) (zabbix.TrafficSeries, error)
}

var _ circuitMetrics = zabbix.Metrics{}

// Replay the responses locally so the examples exercise the actual SDK.
func exampleProvider(calls *atomic.Int32) *zabbix.Client {
	transport := metricTransport(func(_ context.Context, rpc metricRPC) any {
		calls.Add(1)
		switch rpc.Method {
		case "host.get":
			hosts := make([]zabbix.Host, 0, len(rpc.Params.HostIDs))
			for _, id := range rpc.Params.HostIDs {
				hosts = append(hosts, zabbix.Host{HostID: zabbix.HostID(id), Status: "0", MaintenanceStatus: "0"})
			}
			return hosts
		case "item.get":
			items := make([]zabbix.Item, 0, len(rpc.Params.ItemIDs))
			for _, id := range rpc.Params.ItemIDs {
				if id == "99" {
					continue
				}
				items = append(items, rateItem(id[:1], id))
			}
			return items
		case "history.get":
			return []zabbix.HistoryValue{{ItemID: zabbix.ItemID(rpc.Params.ItemIDs[0]), Clock: "3600", Value: "125"}}
		default:
			return errors.New("unexpected example rpc")
		}
	})
	hc := &http.Client{Transport: transport, Timeout: 20 * time.Second}
	client, err := zabbix.New("https://monitor.example/api_jsonrpc.php", zabbix.Version74,
		zabbix.WithHTTPClient(hc), zabbix.WithAPIToken("fixture-only"), zabbix.WithMaxResponseBytes(4<<20))
	if err != nil {
		panic(err)
	}
	return client
}

// The application authorizes both endpoints and orders the four bindings.
// An unbound port can be omitted before the batch and restored in the UI.
func ExampleMetrics_TrafficBatch_motor() {
	var calls atomic.Int32
	client := exampleProvider(&calls)
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	labels := []string{"A in", "A out", "Z in", "Z out"}
	queries := []zabbix.TrafficQuery{
		{HostID: "1", ItemID: "10", From: 3600, Till: 3660},
		{HostID: "1", ItemID: "11", From: 3600, Till: 3660},
		{HostID: "2", ItemID: "20", From: 3600, Till: 3660},
		{HostID: "2", ItemID: "21", From: 3600, Till: 3660},
	}
	results, err := client.Metrics().TrafficBatch(ctx, queries)
	if err != nil {
		panic(err)
	}
	for i, result := range results {
		switch {
		case result.Err != nil:
			fmt.Println(labels[i], "unavailable")
		case result.Series.SampleCount == 0:
			fmt.Println(labels[i], "empty")
		default:
			fmt.Println(labels[i], "ok")
		}
	}
	fmt.Println("RPCs", calls.Load())
	// Output:
	// A in ok
	// A out ok
	// Z in ok
	// Z out ok
	// RPCs 6
}

// go-admin can keep its provider boundary and map SDK errors to its own
// inventory errors. Convert seconds to milliseconds only at the HTTP boundary.
func ExampleReadTraffic_goAdmin() {
	var calls atomic.Int32
	client := exampleProvider(&calls)
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var source zabbix.TrafficSource = client.Metrics()
	for _, id := range []string{"10", "99", ""} {
		s, err := zabbix.ReadTraffic(ctx, source, zabbix.TrafficQuery{HostID: "1", ItemID: zabbix.ItemID(id), From: 3600, Till: 3660})
		switch {
		case errors.Is(err, zabbix.MetricErrorInvalidQuery):
			fmt.Println("invalid input")
		case errors.Is(err, zabbix.MetricErrorUnavailable):
			fmt.Println("binding unavailable")
		case err != nil:
			panic(err)
		default:
			for _, point := range s.Points {
				if point.BPS != nil {
					fmt.Println(point.Clock*1000, *point.BPS)
				}
			}
		}
	}
	// Output:
	// 3600000 1000
	// binding unavailable
	// invalid input
}
