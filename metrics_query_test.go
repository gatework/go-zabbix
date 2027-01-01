package zabbix_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gatework/go-zabbix"
)

type metricsRPCRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      int64          `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params"`
}

func metricsFixture(t *testing.T, response map[string]any) (zabbix.Metrics, <-chan metricsRPCRequest) {
	t.Helper()
	requests := make(chan metricsRPCRequest, 2)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer fixture-secret" {
			t.Error("SDK request did not preserve POST/token authentication")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var request metricsRPCRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if request.JSONRPC != "2.0" {
			t.Errorf("JSON-RPC version = %q", request.JSONRPC)
		}
		select {
		case requests <- request:
		default:
			t.Error("unexpected extra SDK request")
		}
		body := map[string]any{"jsonrpc": "2.0", "id": request.ID}
		maps.Copy(body, response)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	httpClient := server.Client()
	httpClient.Timeout = 20 * time.Second
	client, err := zabbix.New(server.URL, zabbix.Version74,
		zabbix.WithHTTPClient(httpClient),
		zabbix.WithAPIToken("fixture-secret"),
		zabbix.WithMaxResponseBytes(4<<20),
	)
	if err != nil {
		t.Fatal(err)
	}
	p := client.Metrics()
	return p, requests
}

func assertMetricsRequest(t *testing.T, requests <-chan metricsRPCRequest, method, params string) {
	t.Helper()
	var want map[string]any
	if err := json.Unmarshal([]byte(params), &want); err != nil {
		t.Fatal(err)
	}
	select {
	case request := <-requests:
		if request.Method != method || !reflect.DeepEqual(request.Params, want) {
			t.Fatalf("encoded query = %s %#v; want %s %#v", request.Method, request.Params, method, want)
		}
	default:
		t.Fatal("SDK did not send a request")
	}
}

func TestMetricsHostAndItemLookupsAreBoundedAndRejectWrongOwnership(t *testing.T) {
	hostRows := make([]map[string]string, 51)
	for i := range hostRows {
		hostRows[i] = map[string]string{"hostid": fmt.Sprint(i + 1), "name": "Router", "host": "router"}
	}
	p, requests := metricsFixture(t, map[string]any{"result": hostRows})
	hosts, err := p.Hosts(t.Context(), " router ")
	if err != nil || len(hosts.Items) != 50 || !hosts.HasMore || hosts.Items[49].ID != "50" {
		t.Fatalf("host bound: %+v %v", hosts, err)
	}
	assertMetricsRequest(t, requests, "host.get", `{
		"output":["hostid","name","host","status","maintenance_status","maintenance_type"],"search":{"name":"router","host":"router"},
		"searchByAny":true,"sortfield":["name"],"limit":51
	}`)
	p, requests = metricsFixture(t, map[string]any{"result": []map[string]string{
		{"itemid": "1", "hostid": "1", "name": "Receive", "key_": "net.if.in", "units": "bps", "value_type": "3", "status": "0"},
		{"itemid": "2", "hostid": "2", "name": "Other host", "units": "bps", "value_type": "3", "status": "0"},
		{"itemid": "3", "hostid": "1", "units": "B", "value_type": "3", "status": "0"},
		{"itemid": "4", "hostid": "1", "units": "bps", "value_type": "1", "status": "0"},
		{"itemid": "5", "hostid": "1", "units": "Bps", "value_type": "0", "status": "1"},
	}})
	items, err := p.Items(t.Context(), "1", "")
	if err != nil || len(items.Items) != 1 || items.Items[0].ID != "1" || items.HasMore {
		t.Fatalf("unsafe items: %+v %v", items, err)
	}
	assertMetricsRequest(t, requests, "item.get", `{
		"output":["itemid","hostid","name","key_","units","value_type","status","state","lastvalue","lastclock","lastns"],
		"hostids":["1"],"filter":{"value_type":["0","3"],"status":"0","units":["bps","Bps"]},
		"sortfield":["name","itemid"],"limit":201
	}`)
	for _, keyword := range []string{"", strings.Repeat("a", 129), "a\x00b"} {
		if _, err = p.Hosts(t.Context(), keyword); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
			t.Fatalf("bad host search: %v", err)
		}
	}
}

func TestMetrics_ItemsRetainsProbeUntilAfterFiltering(t *testing.T) {
	rows := make([]map[string]string, 201)
	for i := range rows {
		rows[i] = map[string]string{
			"itemid": fmt.Sprint(i + 1), "hostid": "2", "name": "Receive", "key_": "net.if.in",
			"units": "Bps", "value_type": "0", "status": "0",
		}
	}
	rows[200]["hostid"] = "1"
	p, requests := metricsFixture(t, map[string]any{"result": rows})
	items, err := p.Items(t.Context(), "1", " Receive ")
	if err != nil || len(items.Items) != 1 || items.Items[0].ID != "201" || items.HasMore {
		t.Fatalf("lost the valid 201st row, or counted rejected rows: %+v %v", items, err)
	}
	// Zabbix applies searchByAny to filter as well. Two single-field
	// searches keep the exact filters conjunctive before the limit.
	for _, field := range []string{"name", "key_"} {
		assertMetricsRequest(t, requests, "item.get", fmt.Sprintf(`{
			"output":["itemid","hostid","name","key_","units","value_type","status","state","lastvalue","lastclock","lastns"],
			"hostids":["1"],"filter":{"value_type":["0","3"],"status":"0","units":["bps","Bps"]},
			"search":{"%s":"Receive"},"sortfield":["name","itemid"],"limit":201
		}`, field))
	}
}

func TestMetricsHostAndItemBindings(t *testing.T) {
	p, requests := metricsFixture(t, map[string]any{"result": []map[string]string{
		{"hostid": "1", "name": "Router", "host": "router"},
	}})
	host, err := p.Host(t.Context(), "1")
	if err != nil || host != (zabbix.MonitoredHost{ID: "1", Name: "Router", Host: "router"}) {
		t.Fatalf("host = %+v, %v", host, err)
	}
	assertMetricsRequest(t, requests, "host.get", `{
		"output":["hostid","name","host","status","maintenance_status","maintenance_type"],"hostids":["1"],"limit":2
	}`)
	p, requests = metricsFixture(t, map[string]any{"result": []map[string]string{
		{
			"itemid": "10", "hostid": "1", "name": "Receive", "key_": "net.if.in", "units": "Bps",
			"value_type": "0", "status": "0", "state": "1", "lastvalue": "12.5", "lastclock": "1234",
		},
	}})
	item, err := p.Item(t.Context(), "10")
	want := zabbix.MonitoredItem{
		ID: "10", HostID: "1", Name: "Receive", Key: "net.if.in", Units: "Bps",
		ValueType: "0", Status: "0", State: "1", LastValue: "12.5", LastClock: 1234,
	}
	if err != nil || item != want || !item.IsRateFor("1") {
		t.Fatalf("item = %+v, %v; want %+v", item, err, want)
	}
	assertMetricsRequest(t, requests, "item.get", `{
		"output":["itemid","hostid","name","key_","units","value_type","status","state","lastvalue","lastclock","lastns"],
		"itemids":["10"],"limit":2
	}`)
	for _, tc := range []struct {
		name   string
		result string
	}{
		{name: "missing", result: `[]`},
		{name: "wrong identity", result: `[{"hostid":"2","itemid":"2"}]`},
		{name: "multiple", result: `[{"hostid":"1","itemid":"1"},{"hostid":"1","itemid":"1"}]`},
		{name: "invalid text", result: `[{"hostid":"1","itemid":"1","name":"bad\u0000name"}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, requests := metricsFixture(t, map[string]any{"result": json.RawMessage(tc.result)})
			if _, err := p.Host(t.Context(), "1"); !errors.Is(err, zabbix.MetricErrorUnavailable) {
				t.Fatalf("host binding error = %v", err)
			}
			<-requests
			if _, err := p.Item(t.Context(), "1"); !errors.Is(err, zabbix.MetricErrorUnavailable) {
				t.Fatalf("item binding error = %v", err)
			}
		})
	}
}

func TestMetricsItemsMalformedList(t *testing.T) {
	p, _ := metricsFixture(t, map[string]any{"result": json.RawMessage(`[null]`)})
	items, err := p.Items(t.Context(), "1", "")
	if err == nil || len(items.Items) != 0 || items.HasMore {
		t.Fatalf("malformed list = %+v, %v; want upstream error", items, err)
	}
}

func TestMetricsHistoryCapValueTypesAndTrendQuery(t *testing.T) {
	for _, valueType := range []string{"0", "3"} {
		t.Run(valueType, func(t *testing.T) {
			result := make([]map[string]string, 12002)
			for i := range result {
				result[i] = map[string]string{"itemid": "10", "clock": fmt.Sprint(20000 - i), "value": "1.25"}
			}
			result[12000]["value"] = "900"
			p, requests := metricsFixture(t, map[string]any{"result": result})
			rowsResult, err := p.History(t.Context(), zabbix.HistoryQuery{ItemID: "10", ValueType: zabbix.MetricValueType(valueType), Window: zabbix.MetricWindow{From: 0, Till: 20000}})
			rows, partial := rowsResult.Samples, rowsResult.Truncated
			if err != nil || len(rows) != 12001 || !partial || rows[12000].Value != "900" {
				t.Fatalf("history cap: %d %v %v", len(rows), partial, err)
			}
			assertMetricsRequest(t, requests, "history.get", fmt.Sprintf(`{
				"output":["itemid","clock","value"],"itemids":["10"],"history":%s,"time_from":0,"time_till":20000,
				"sortfield":["clock"],"sortorder":["DESC"],"limit":12001
			}`, valueType))
		})
	}
	p, requests := metricsFixture(t, map[string]any{"result": []map[string]string{
		{"itemid": "10", "clock": "1000", "num": "3", "value_avg": "12.5", "value_max": "900"},
		{"itemid": "10", "clock": "0", "num": "1", "value_avg": "2", "value_max": "3"},
	}})
	rowsResult, err := p.Trends(t.Context(), zabbix.TrendQuery{ItemID: "10", Window: zabbix.MetricWindow{From: 0, Till: 2000}})
	rows, partial := rowsResult.Trends, rowsResult.Truncated
	if err != nil || partial || len(rows) != 2 || rows[0] != (zabbix.MetricTrend{Clock: 1000, Count: 3, Avg: "12.5", Max: "900"}) || rows[1].Clock != 0 {
		t.Fatalf("trend observations changed: %+v %v %v", rows, partial, err)
	}
	assertMetricsRequest(t, requests, "trend.get", `{
		"output":["itemid","clock","num","value_avg","value_max"],"itemids":["10"],"time_from":0,"time_till":2000,"limit":201
	}`)
}

func TestMetricsTrendProbeRemainsAvailableForPeak(t *testing.T) {
	result := make([]map[string]string, 202)
	for i := range result {
		result[i] = map[string]string{"itemid": "10", "clock": fmt.Sprint(i * 3600), "num": "1", "value_avg": "1", "value_max": "1"}
	}
	result[200]["value_max"] = "900"
	p, _ := metricsFixture(t, map[string]any{"result": result})
	rowsResult, err := p.Trends(t.Context(), zabbix.TrendQuery{ItemID: "10", Window: zabbix.MetricWindow{From: 0, Till: 200 * 3600}})
	rows, partial := rowsResult.Trends, rowsResult.Truncated
	if err != nil || !partial || len(rows) != 201 || rows[200].Max != "900" {
		t.Fatalf("trend probe lost: length=%d partial=%v error=%v", len(rows), partial, err)
	}
}

func TestMetricsEmptySeriesPreserveZeroTimeBounds(t *testing.T) {
	p, requests := metricsFixture(t, map[string]any{"result": json.RawMessage(`[]`)})
	samplesResult, err := p.History(t.Context(), zabbix.HistoryQuery{ItemID: "10", ValueType: zabbix.MetricValueFloat, Window: zabbix.MetricWindow{From: 0, Till: 0}})
	samples, partial := samplesResult.Samples, samplesResult.Truncated
	if err != nil || partial || samples == nil || len(samples) != 0 {
		t.Fatalf("empty history = %+v, %v, %v", samples, partial, err)
	}
	assertMetricsRequest(t, requests, "history.get", `{
		"output":["itemid","clock","value"],"itemids":["10"],"history":0,"time_from":0,"time_till":0,
		"sortfield":["clock"],"sortorder":["DESC"],"limit":12001
	}`)
	trends, err := p.Trends(t.Context(), zabbix.TrendQuery{ItemID: "10", Window: zabbix.MetricWindow{From: 0, Till: 0}})
	if err != nil || trends.Truncated || trends.Trends == nil || len(trends.Trends) != 0 {
		t.Fatalf("empty trends = %+v, %v, %v", trends, trends.Truncated, err)
	}
	assertMetricsRequest(t, requests, "trend.get", `{
		"output":["itemid","clock","num","value_avg","value_max"],"itemids":["10"],"time_from":0,"time_till":0,"limit":201
	}`)
}

func TestMetricsSampleTimesAndCountsRejectMalformedValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result string
		trend  bool
	}{
		{name: "history invalid clock", result: `[{"itemid":"10","clock":"invalid","value":"1"}]`},
		{name: "history clock beyond milliseconds", result: `[{"itemid":"10","clock":"9223372036854776","value":"1"}]`},
		{name: "trend clock beyond milliseconds", result: `[{"itemid":"10","clock":"9223372036854776","num":"1"}]`, trend: true},
		{name: "history negative clock", result: `[{"itemid":"10","clock":"-1","value":"1"}]`},
		{name: "trend negative clock", result: `[{"itemid":"10","clock":"-1","num":"1"}]`, trend: true},
		{name: "trend invalid count", result: `[{"itemid":"10","clock":"0","num":"invalid"}]`, trend: true},
		{name: "trend negative count", result: `[{"itemid":"10","clock":"0","num":"-1"}]`, trend: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := metricsFixture(t, map[string]any{"result": json.RawMessage(tc.result)})
			var err error
			if tc.trend {
				_, err = p.Trends(t.Context(), zabbix.TrendQuery{ItemID: "10", Window: zabbix.MetricWindow{From: 0, Till: 1000}})
			} else {
				_, err = p.History(t.Context(), zabbix.HistoryQuery{ItemID: "10", ValueType: zabbix.MetricValueFloat, Window: zabbix.MetricWindow{From: 0, Till: 1000}})
			}
			if !errors.Is(err, zabbix.MetricErrorInvalidData) {
				t.Fatalf("malformed observation error = %v", err)
			}
		})
	}
}

func TestMetrics_HostsRejectsPartialOutput(t *testing.T) {
	t.Parallel()
	rows := make([]zabbix.Host, 51)
	for i := range rows {
		rows[i].HostID = zabbix.HostID(fmt.Sprint(i + 1))
	}
	rows[49].HostID = "invalid"
	p, _ := metricsFixture(t, map[string]any{"result": rows})
	got, err := p.Hosts(t.Context(), "router")
	if !errors.Is(err, zabbix.MetricErrorInvalidData) || got.HasMore || got.Items == nil || len(got.Items) != 0 {
		t.Fatalf("non-atomic host response = %+v, %v", got, err)
	}
}

func TestMetrics_ItemsDeduplicatesAndOrdersSearchResults(t *testing.T) {
	t.Parallel()
	large := "9007199254740993"
	other := rateItem("1", "20")
	other.Name = "other"
	client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		p := rpc.Params
		if rpc.Method != "item.get" || p.SearchByAny || len(p.Search) != 1 || p.Limit != 201 {
			return errors.New("search could include unrelated non-rate items before limiting")
		}
		if p.Search["name"] == "net" {
			return []zabbix.Item{rateItem("1", large), rateItem("1", "10")}
		}
		if p.Search["key_"] == "net" {
			return []zabbix.Item{other, rateItem("1", "10"), rateItem("1", "2")}
		}
		return errors.New("unexpected search")
	})
	results, err := client.Metrics().Items(t.Context(), "1", "net")
	if err != nil || results.HasMore || len(results.Items) != 4 {
		t.Fatalf("search = %+v, %v", results, err)
	}
	for i, id := range []string{"20", "2", "10", large} {
		if string(results.Items[i].ID) != id {
			t.Fatalf("search result %d = %q, want %q", i, results.Items[i].ID, id)
		}
	}
}

func TestMetrics_ItemsCombinedBound(t *testing.T) {
	t.Parallel()
	for _, count := range []int{200, 201} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			t.Parallel()
			client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				first, last := 1, 150
				if rpc.Params.Search["key_"] != "" {
					first, last = 100, count
				}
				var rows []zabbix.Item
				for i := first; i <= last; i++ {
					rows = append(rows, rateItem("1", fmt.Sprint(i)))
				}
				return rows
			})
			got, err := client.Metrics().Items(t.Context(), "1", "uplink")
			if err != nil || got.HasMore != (count > 200) || len(got.Items) != 200 || got.Items[199].ID != "200" {
				t.Fatalf("merged results = %d, more=%v, err=%v", len(got.Items), got.HasMore, err)
			}
		})
	}
}

func TestMetrics_ItemsFailureDiscardsFirstResult(t *testing.T) {
	t.Parallel()
	upstream := errors.New("second lookup failed")
	for _, want := range []error{upstream, zabbix.AuthenticationErrorStateChanged, context.Canceled} {
		t.Run(want.Error(), func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var client *zabbix.Client
			client = newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				if rpc.Params.Search["key_"] != "" {
					if !errors.Is(want, upstream) {
						t.Error("sent second lookup despite invalidated first lookup")
					}
					return upstream
				}
				if errors.Is(want, zabbix.AuthenticationErrorStateChanged) {
					client.ClearCredentials()
				}
				if errors.Is(want, context.Canceled) {
					cancel()
				}
				return []zabbix.Item{rateItem("1", "10")}
			})
			got, err := client.Metrics().Items(ctx, "1", "uplink")
			if !errors.Is(err, want) || got.HasMore || got.Items == nil || len(got.Items) != 0 {
				t.Fatalf("partial search leaked = %+v, %v", got, err)
			}
		})
	}
}
