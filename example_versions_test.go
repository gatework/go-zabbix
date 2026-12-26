package zabbix_test

import (
	"context"
	"errors"
	"fmt"
	"net/http/cookiejar"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/gatework/go-zabbix"
)

func ExampleDial() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, err := zabbix.Dial(ctx, os.Getenv("ZABBIX_URL"),
		zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	fmt.Println(client.Version(), client.Version().Supports("apmtrace.get"))
}

func ExampleVersion_Supports() {
	for _, v := range []zabbix.Version{zabbix.Version74, zabbix.Version80} {
		fmt.Println(v, v.Supports("host.get"), v.Supports("apmtrace.get"), v.Supports("hostinterface.update"))
	}
	// Output:
	// 7.4 true false true
	// 8.0 true true false
}

func ExampleAPMTraceAPI_Get() {
	client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80,
		zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	end := time.Now()
	traces, err := client.APMTrace().Get(ctx, zabbix.APMTraceGetParams{
		TimeFrom: new(end.Add(-5 * time.Minute).Unix()), TimeTill: new(end.Unix()),
		Output: zabbix.Fields("traceid", "duration", "span_count"), Limit: 10,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(len(traces))
}

func ExampleHistoryAPI_Get_json() {
	client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80,
		zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	rows, err := client.History().Get(ctx, zabbix.HistoryGetParams{
		ItemIDs: []zabbix.ItemID{"42001"}, History: new(zabbix.ItemValueTypeJSON),
		MaxValueSize: new(zabbix.FullHistoryValue), Limit: 1,
	})
	if err != nil {
		panic(err)
	}
	// The client's response limit still applies.
	fmt.Println(len(rows))
}

func ExampleWithAPICookieJar() {
	jar, err := cookiejar.New(nil)
	if err != nil {
		panic(err)
	}
	// Use a dedicated jar when the API's reverse proxy sets a routing cookie.
	client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80,
		zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")), zabbix.WithAPICookieJar(jar))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	hosts, err := client.Host().Get(ctx, zabbix.HostGetParams{Output: zabbix.Fields("hostid"), Limit: 1})
	if err != nil {
		panic(err)
	}
	fmt.Println(len(hosts))
}

func ExampleServerInfoAPI_Get() {
	client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80,
		zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	settings, err := client.Settings().GetFields(ctx, zabbix.Fields("serverid"))
	if err != nil {
		panic(err)
	}
	// The heartbeat call uses the server UUID without the API token or cookies.
	info, err := client.ServerInfo().Get(ctx, zabbix.ServerInfoGetParams{ServerID: settings.ServerID})
	if err != nil {
		panic(err)
	}
	fmt.Println(info.LastAccess)
}

func ExampleItemPrototypeAPI_GetByHostGroups() {
	client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80,
		zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	rows, err := client.ItemPrototype().GetByHostGroups(ctx, []zabbix.HostGroupID{"31", "32"})
	if err != nil {
		panic(err)
	}
	fmt.Println(len(rows))
}

func TestPrototypeGroupScope(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		groups []zabbix.HostGroupID
		hosts  []zabbix.Host
		calls  int
		fails  bool
	}{
		{"no groups", []zabbix.HostGroupID{}, nil, 0, false},
		{"no visible hosts", []zabbix.HostGroupID{"31"}, []zabbix.Host{}, 1, false},
		{"missing ID", []zabbix.HostGroupID{"31"}, []zabbix.Host{{}}, 1, true},
		{"two hosts", []zabbix.HostGroupID{"31", "32"}, []zabbix.Host{{HostID: "5"}, {HostID: "9"}}, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			calls := 0
			client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				calls++
				switch rpc.Method {
				case "host.get":
					if !slices.Equal(rpc.Params.GroupIDs, tc.groups) {
						t.Error("incorrect host group scope")
					}
					return tc.hosts
				case "itemprototype.get":
					if !slices.Equal(rpc.Params.HostIDs, []string{"5", "9"}) {
						t.Error("incorrect prototype host scope")
					}
					return []zabbix.ItemPrototype{{HostID: "9", ItemID: "100"}}
				}
				return errors.New("unexpected example RPC")
			})
			defer client.CloseIdleConnections()
			rows, err := client.ItemPrototype().GetByHostGroups(t.Context(), tc.groups)
			if tc.calls == 2 && (len(rows) != 1 || rows[0].ItemID != "100" || rows[0].HostID != "9") {
				t.Error("missing prototype from the requested group")
			}
			if calls != tc.calls || (err != nil) != tc.fails || (rows == nil) != tc.fails {
				t.Fatalf("calls=%d, rows=%v, error=%v", calls, rows, err)
			}
		})
	}
}

func ExampleEventAPI_TriggerItems() {
	client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80, zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	result, err := client.Event().TriggerItems(ctx, "9007199254740993")
	if errors.Is(err, zabbix.ErrTriggerUnavailable) {
		return
	}
	if err != nil {
		panic(err)
	}
	for _, item := range result.Items {
		fmt.Println(result.TriggerID, item.HostID, item.ItemID)
	}
}

func ExampleCorrelationAPI_Create() {
	// Prepare a disabled rule for review before applying it.
	group := zabbix.HostGroupID("31")
	rule := zabbix.CorrelationCreateParams{
		Name: "Resolve previous site alert", Status: new(1),
		Filter: &zabbix.CorrelationFilterInput{EvalType: 1, Conditions: []zabbix.CorrelationConditionInput{
			{Type: zabbix.CorrelationEventTagPair, OldTag: new("site"), NewTag: new("site")},
			{Type: zabbix.CorrelationNewEventHostGroup, GroupID: &group, Operator: new(0)},
		}},
		Operations: []zabbix.CorrelationOperationInput{{Type: zabbix.CorrelationCloseOldEvent}},
	}
	fmt.Println(rule.Name, *rule.Filter.Conditions[1].GroupID)
	// Output: Resolve previous site alert 31
}
