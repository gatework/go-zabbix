package zabbix_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/gatework/go-zabbix"
)

func TestRateBindings(t *testing.T) {
	t.Parallel()
	calls := 0
	c := newMetricClient(t, func(_ context.Context, req metricRPC) any {
		calls++
		switch req.Method {
		case "host.get":
			if !slices.Equal(req.Params.HostIDs, []string{"1", "2", "3"}) {
				t.Fatal("unbounded host lookup")
			}
			return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}, {HostID: "2", Status: "0", MaintenanceStatus: "0"}}
		case "item.get":
			if !slices.Equal(req.Params.ItemIDs, []string{"10", "11", "12", "13", "14", "15"}) {
				t.Fatal("unbounded item lookup")
			}
			unsupported := rateItem("1", "11")
			unsupported.State = "1"
			packets := rateItem("1", "12")
			packets.Units = "pps"
			off := rateItem("1", "13")
			off.Status = "1"
			return []zabbix.Item{off, packets, unsupported, rateItem("1", "10"), rateItem("1", "15"), rateItem("1", "15")}
		default:
			t.Fatal("binding sampled traffic")
			return nil
		}
	})
	if empty, err := c.Metrics().ResolveRateBindings(t.Context(), nil); err != nil || empty == nil || len(empty) != 0 {
		t.Fatal("empty bindings", err)
	}
	if _, err := c.Metrics().ResolveRateBindings(t.Context(), make([]zabbix.RateBinding, 65)); !errors.Is(err, zabbix.MetricErrorInvalidQuery) || calls != 0 {
		t.Fatal("failed batch bound")
	}
	bindings := []zabbix.RateBinding{
		{HostID: "1", ItemID: "10"}, {HostID: "2", ItemID: "10"}, {HostID: "1", ItemID: "10"},
		{HostID: "1", ItemID: "11"}, {HostID: "1", ItemID: "12"}, {HostID: "1", ItemID: "13"},
		{HostID: "1", ItemID: "14"}, {HostID: "1", ItemID: "15"}, {HostID: "3", ItemID: "16"}, {HostID: "1"},
	}
	got, err := c.Metrics().ResolveRateBindings(t.Context(), bindings)
	if err != nil || len(got) != len(bindings) || calls != 2 {
		t.Fatalf("binding batch: %d reads, %d rows, %v", calls, len(got), err)
	}
	if got[0].Err != nil || got[0].Host.ID != "1" || got[0].Item.ID != "10" || !got[0].Sampleable || got[2] != got[0] {
		t.Fatal("ordered bindings lost")
	}
	if got[3].Err != nil || got[3].Sampleable || got[3].Item.ID != "11" {
		t.Fatal("unsupported rate is still a binding")
	}
	for _, i := range []int{1, 4, 5, 6, 7, 8} {
		if !errors.Is(got[i].Err, zabbix.MetricErrorUnavailable) || got[i].Item.ID != "" {
			t.Errorf("unavailable item at %d", i)
		}
	}
	if !errors.Is(got[9].Err, zabbix.MetricErrorInvalidQuery) {
		t.Error("invalid pair was not isolated")
	}
}

func TestTriggerItems(t *testing.T) {
	t.Parallel()
	const event = `[{"eventid":"5","source":"0","object":"0","objectid":"7"}]`
	for _, tc := range []struct {
		name, first, second string
		calls               int
		unavailable         bool
	}{
		{"absent", `[]`, "", 1, true},
		{"discovery", `[{"eventid":"5","source":"1","object":"1","objectid":"7"}]`, "", 1, true},
		{"different event", `[{"eventid":"1","source":"0","object":"0","objectid":"7"}]`, "", 1, false},
		{"invisible trigger", event, `[]`, 2, true},
		{"different trigger", event, `[{"triggerid":"8","items":[]}]`, 2, false},
		{"missing selection", event, `[{"triggerid":"7"}]`, 2, false},
		{"missing owner", event, `[{"triggerid":"7","items":[{"itemid":"1"}]}]`, 2, false},
		{"duplicate", event, `[{"triggerid":"7","items":[{"itemid":"1","hostid":"1"},{"itemid":"01","hostid":"1"}]}]`, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			calls := 0
			c := newMetricClient(t, func(_ context.Context, req metricRPC) any {
				calls++
				if req.Method == "event.get" {
					return json.RawMessage(tc.first)
				}
				if req.Method != "trigger.get" || tc.second == "" {
					t.Fatal("unexpected lookup")
				}
				return json.RawMessage(tc.second)
			})
			got, err := c.Event().TriggerItems(t.Context(), "5")
			if got.Items != nil || got.TriggerID != "" || err == nil || errors.Is(err, zabbix.ErrTriggerUnavailable) != tc.unavailable || calls != tc.calls {
				t.Fatalf("%d calls, err=%v", calls, err)
			}
		})
	}
}

func TestScopedReadFailures(t *testing.T) {
	t.Parallel()
	for _, change := range []string{"credentials", "cancel", "transport"} {
		for _, op := range []string{"bindings", "event", "prototypes"} {
			t.Run(op+"/"+change, func(t *testing.T) {
				t.Parallel()
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				var c *zabbix.Client
				failure := errors.New("test transport failure")
				var want error
				calls := 0
				c = newMetricClient(t, func(_ context.Context, req metricRPC) any {
					calls++
					if calls == 2 {
						switch change {
						case "credentials":
							c.ClearCredentials()
							want = zabbix.AuthenticationErrorStateChanged
						case "cancel":
							cancel()
							want = context.Canceled
						case "transport":
							want = failure
							return failure
						}
					}
					switch req.Method {
					case "host.get":
						return []zabbix.Host{{HostID: "1", Status: "0", MaintenanceStatus: "0"}}
					case "item.get":
						return []zabbix.Item{rateItem("1", "10")}
					case "event.get":
						return []zabbix.Event{{EventID: "1", Source: "0", Object: "0", ObjectID: "2"}}
					case "trigger.get":
						return []zabbix.Trigger{{TriggerID: "2", Items: []zabbix.Item{}}}
					case "itemprototype.get":
						return []zabbix.ItemPrototype{{ItemID: "7", HostID: "1"}}
					}
					return failure
				})
				var err error
				var leaked bool
				switch op {
				case "bindings":
					var rows []zabbix.RateBindingResult
					rows, err = c.Metrics().ResolveRateBindings(ctx, []zabbix.RateBinding{{HostID: "1", ItemID: "10"}})
					leaked = rows != nil
				case "event":
					var result zabbix.TriggerItemsResult
					result, err = c.Event().TriggerItems(ctx, "1")
					leaked = result.Items != nil || result.TriggerID != ""
				case "prototypes":
					var rows []zabbix.ItemPrototype
					rows, err = c.ItemPrototype().GetByHostGroups(ctx, []zabbix.HostGroupID{"1"})
					leaked = rows != nil
				}
				if leaked || calls != 2 || !errors.Is(err, want) {
					t.Fatalf("leaked=%v, calls=%d err=%v", leaked, calls, err)
				}
			})
		}
	}
}

func ExampleMetrics_ResolveRateBindings() {
	var calls atomic.Int32
	c := exampleProvider(&calls)
	defer c.CloseIdleConnections()
	results, err := c.Metrics().ResolveRateBindings(context.Background(), []zabbix.RateBinding{
		{HostID: "1", ItemID: "10"}, {HostID: "2", ItemID: "10"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(results[0].Sampleable, errors.Is(results[1].Err, zabbix.MetricErrorUnavailable), calls.Load())
	// Output: true true 2
}

func TestTriggerItemScope(t *testing.T) {
	t.Parallel()
	for _, items := range [][]zabbix.Item{{}, {{ItemID: "13", HostID: "4"}, {ItemID: "14", HostID: "5"}}} {
		calls := 0
		c := newMetricClient(t, func(_ context.Context, req metricRPC) any {
			calls++
			switch req.Method {
			case "event.get":
				if !slices.Equal(req.Params.EventIDs, []zabbix.EventID{"9007199254740993"}) {
					t.Fatal("incorrect event scope")
				}
				return []zabbix.Event{{EventID: "9007199254740993", Source: "0", Object: "0", ObjectID: "7"}}
			case "trigger.get":
				if !slices.Equal(req.Params.TriggerIDs, []zabbix.TriggerID{"7"}) ||
					!slices.Equal(req.Params.SelectItems, []string{"itemid", "hostid", "name", "key_"}) {
					t.Fatal("incorrect trigger or item scope")
				}
				return []zabbix.Trigger{{TriggerID: "7", Items: items}}
			}
			return errors.New("unexpected request")
		})
		got, err := c.Event().TriggerItems(t.Context(), "9007199254740993")
		if err != nil || calls != 2 || got.EventID != "9007199254740993" || got.TriggerID != "7" ||
			got.Items == nil || len(got.Items) != len(items) {
			t.Fatalf("unexpected result, calls=%d, err=%v", calls, err)
		}
		for i, item := range got.Items {
			if item.ItemID != items[i].ItemID || item.HostID != items[i].HostID {
				t.Errorf("wrong item or host at %d", i)
			}
		}
	}
}

func TestAmbiguousWorkflowFields(t *testing.T) {
	t.Parallel()
	const host = `[{"hostid":"1"}]`
	const event = `[{"eventid":"5","source":"0","object":"0","objectid":"7"}]`
	for _, tc := range []struct{ op, first, second string }{
		{"bindings", `[{"hostid":"2","hostid":"1"}]`, ""},
		{"bindings", host, `[{"itemid":"19","itemid":"10","hostid":"1","status":"0","value_type":"3","units":"bps","state":"0"}]`},
		{"bindings", host, `[{"itemid":"10","hostid":"2","HostID":"1","status":"0","value_type":"3","units":"bps","state":"0"}]`},
		{"bindings", host, `[{"itemid":"10","hostid":"1","status":"1","status":"0","value_type":"3","units":"bps","state":"0"}]`},
		{"event", `[{"eventid":"5","source":"1","source":"0","object":"0","objectid":"7"}]`, ""},
		{"event", event, `[{"triggerid":"8","triggerid":"7","items":[]}]`},
		{"event", event, `[{"triggerid":"7","items":null,"items":[]}]`},
		{"event", event, `[{"triggerid":"7","items":[{"itemid":"10","hostid":"2","hostid":"1"}]}]`},
		{"prototypes", `[{"hostid":"2","HOSTID":"1"}]`, ""},
		{"prototypes", host, `[{"itemid":"10","hostid":"2","hostid":"1"}]`},
		{"prototypes", host, `[{"itemid":"11","itemid":"10","hostid":"1"}]`},
	} {
		t.Run(tc.op, func(t *testing.T) {
			t.Parallel()
			responses := []string{tc.first}
			if tc.second != "" {
				responses = append(responses, tc.second)
			}
			c := newMetricClient(t, func(_ context.Context, req metricRPC) any {
				if len(responses) == 0 {
					t.Fatalf("continued with %s after ambiguous result", req.Method)
				}
				raw := responses[0]
				responses = responses[1:]
				return json.RawMessage(raw)
			})
			var err error
			var partial bool
			switch tc.op {
			case "bindings":
				var rows []zabbix.RateBindingResult
				rows, err = c.Metrics().ResolveRateBindings(t.Context(), []zabbix.RateBinding{{HostID: "1", ItemID: "10"}})
				partial = rows != nil
			case "event":
				var got zabbix.TriggerItemsResult
				got, err = c.Event().TriggerItems(t.Context(), "5")
				partial = got.Items != nil || got.EventID != "" || got.TriggerID != ""
			case "prototypes":
				var rows []zabbix.ItemPrototype
				rows, err = c.ItemPrototype().GetByHostGroups(t.Context(), []zabbix.HostGroupID{"1"})
				partial = rows != nil
			}
			if req, ok := errors.AsType[*zabbix.RequestError](err); !ok || req.Kind != zabbix.ErrorKindProtocol || partial || len(responses) != 0 {
				t.Fatalf("ambiguous result, partial=%v, err=%v", partial, err)
			}
		})
	}
}
