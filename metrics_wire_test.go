package zabbix_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/gatework/go-zabbix"
)

// Synthetic 7.4 shapes based on the Zabbix history_elastic.c writer,
// CHistory::getFromElasticsearch and CTrend::getFromElasticsearch.
func TestMetrics_ElasticsearchResponses(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/metrics_elasticsearch_7_4.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		History json.RawMessage
		Log     json.RawMessage
		Trend   json.RawMessage
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const id = "9007199254740993"
	var calls atomic.Int32
	client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
		calls.Add(1)
		switch rpc.Method {
		case "host.get":
			return []zabbix.Host{{HostID: "1"}}
		case "item.get":
			return []zabbix.Item{rateItem("1", id)}
		case "trend.get":
			return fixture.Trend
		case "history.get":
			return fixture.History
		default:
			return errors.New("unexpected RPC")
		}
	})
	history, err := client.History().Get(t.Context(), zabbix.HistoryGetParams{ItemIDs: []string{id}})
	if err != nil || len(history) != 2 || history[0].ItemID != id || history[0].NS != "123" || history[1].Value != "0" {
		t.Fatalf("Elasticsearch history = %+v, %v", history, err)
	}
	trends, err := client.Trend().Get(t.Context(), zabbix.TrendGetParams{ItemIDs: []string{id}})
	want := zabbix.Trend{ItemID: id, Clock: "3600", Num: "2", ValueMin: "0", ValueAvg: "62.5", ValueMax: "125"}
	if err != nil || len(trends) != 1 || trends[0] != want {
		t.Fatalf("Elasticsearch trends = %+v, %v", trends, err)
	}
	results, err := client.Metrics().TrafficBatch(t.Context(), []zabbix.TrafficQuery{
		{HostID: "1", ItemID: id, From: 3500, Till: 3600},
		{HostID: "1", ItemID: id, From: 3500, Till: 3600, UseTrends: true},
	})
	if err != nil || len(results) != 2 || calls.Load() != 6 {
		t.Fatalf("series=%d calls=%d err=%v", len(results), calls.Load(), err)
	}
	for i, result := range results {
		got := result.Series
		if result.Err != nil || got.SampleCount != 2-i || got.PeakBPS == nil || *got.PeakBPS != 1000 {
			t.Fatalf("result %d = %+v", i, result)
		}
	}
	if points := results[1].Series.Points; len(points) != 1 || points[0].BPS == nil || *points[0].BPS != 500 {
		t.Fatalf("trend points = %+v", points)
	}

	logClient := newMetricClient(t, func(context.Context, metricRPC) any { return fixture.Log })
	logs, err := logClient.History().Get(t.Context(), zabbix.HistoryGetParams{History: new(zabbix.ItemValueTypeLog)})
	if err != nil || len(logs) != 1 || logs[0].LogEventID != "9007199254740995" ||
		logs[0].Severity != "2" || logs[0].Timestamp != "3597" || logs[0].Source != "test" {
		t.Fatalf("log history = %+v, %v", logs, err)
	}
}

func TestMetrics_StorageResponsesRejectMalformedRows(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, data string
		trend      bool
	}{
		{"invalid SQL id", `[{"itemid":"a"}]`, false},
		{"fractional ES id", `[{"itemid":1.25}]`, false},
		{"exponent ES id", `[{"itemid":1e6}]`, false},
		{"negative ES id", `[{"itemid":-2}]`, false},
		{"malformed ES value", `[{"itemid":1,"value":false}]`, false},
		{"non-object after numeric id", `[{"itemid":1}, null]`, false},
		{"null SQL row", `[{"itemid":"1","clock":"0","value":"1"},null]`, false},
		{"non-object after string id", `[{"itemid":"1"}, []]`, false},
		{"invalid trend id", `[{"itemid":-2}]`, true},
		{"conflicting trend names", `[{"itemid":1,"avg_value":123,"value_avg":"124"}]`, true},
		{"malformed trend sample", `[{"itemid":"1"},{"itemid":1,"avg_value":[]}] `, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := newMetricClient(t, func(context.Context, metricRPC) any { return json.RawMessage(tc.data) })
			var err error
			if tc.trend {
				var rows []zabbix.Trend
				rows, err = client.Trend().Get(t.Context(), zabbix.TrendGetParams{})
				if rows != nil {
					t.Fatalf("partial trend = %+v", rows)
				}
			} else {
				var rows []zabbix.HistoryValue
				rows, err = client.History().Get(t.Context(), zabbix.HistoryGetParams{})
				if rows != nil {
					t.Fatalf("partial history = %+v", rows)
				}
				points, partial, cause := client.Metrics().History(t.Context(), "1", "3", 0, 3600)
				if failure, ok := errors.AsType[*zabbix.RequestError](cause); !ok || failure.Kind != zabbix.ErrorKindDecode || partial || points != nil {
					t.Fatalf("malformed metrics history = %v, partial=%v, error=%v", points, partial, cause)
				}
			}
			if failure, ok := errors.AsType[*zabbix.RequestError](err); !ok || failure.Kind != zabbix.ErrorKindDecode {
				t.Fatalf("shape mismatch error = %v", err)
			}
		})
	}
}

func TestMetrics_RejectsUnownedSamples(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"", "11"} {
		t.Run("item="+id, func(t *testing.T) {
			t.Parallel()
			m := newMetricClient(t, func(context.Context, metricRPC) any {
				return []zabbix.Trend{{ItemID: "10", Clock: "0", Num: "1"}, {ItemID: id, Clock: "3600", Num: "1"}}
			}).Metrics()
			if rows, _, err := m.History(t.Context(), "10", "0", 0, 3600); !errors.Is(err, zabbix.MetricErrorInvalidData) || rows != nil {
				t.Fatalf("unexpected history with wrong source = %+v, %v", rows, err)
			}
			if rows, _, err := m.Trends(t.Context(), "10", 0, 3600); !errors.Is(err, zabbix.MetricErrorInvalidData) || rows != nil {
				t.Fatalf("unexpected trends with wrong source = %+v, %v", rows, err)
			}
		})
	}
}

func FuzzTrend(f *testing.F) {
	f.Add([]byte(`{"itemid":9007199254740993,"num":3,"avg_value":12.5,"max_value":23}`))
	f.Add([]byte(`{"itemid":"10","clock":"3600","value_min":"0"}`))
	f.Add([]byte(`{"value_avg":"12","avg_value":23}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		initial := zabbix.Trend{ItemID: "123", Clock: "5", ValueMax: "8"}
		got := initial
		if err := json.Unmarshal(raw, &got); err != nil {
			if got != initial {
				t.Fatal("failed decode changed the receiver")
			}
			return
		}
		encoded, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		var roundTrip zabbix.Trend
		if err := json.Unmarshal(encoded, &roundTrip); err != nil || !reflect.DeepEqual(roundTrip, got) {
			t.Fatalf("canonical round trip = %+v, %v", roundTrip, err)
		}
	})
}
