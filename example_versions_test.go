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
		Output: []string{"traceid", "duration", "span_count"}, Limit: 10,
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
		ItemIDs: []string{"42001"}, History: new(zabbix.ItemValueTypeJSON),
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
	hosts, err := client.Host().Get(ctx, zabbix.HostGetParams{Output: []string{"hostid"}, Limit: 1})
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
	settings, err := client.Settings().GetFields(ctx, []string{"serverid"})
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

func prototypesForGroups(ctx context.Context, client *zabbix.Client, groupIDs []string) ([]zabbix.ItemPrototype, error) {
	if len(groupIDs) == 0 {
		return []zabbix.ItemPrototype{}, nil
	}
	hosts, err := client.Host().Get(ctx, zabbix.HostGetParams{GroupIDs: groupIDs, Output: []string{"hostid"}})
	if err != nil {
		return nil, err
	}
	if len(hosts) == 0 {
		return []zabbix.ItemPrototype{}, nil
	}
	hostIDs := make([]string, len(hosts))
	for i, host := range hosts {
		if host.HostID == "" {
			return nil, errors.New("missing host ID")
		}
		hostIDs[i] = host.HostID
	}
	return client.ItemPrototype().Get(ctx, zabbix.ItemPrototypeGetParams{HostIDs: hostIDs})
}

func ExampleItemPrototypeAPI_Get_byGroup() {
	client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80,
		zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	rows, err := prototypesForGroups(ctx, client, []string{"31", "32"})
	if err != nil {
		panic(err)
	}
	fmt.Println(len(rows))
}

func TestPrototypeGroupScope(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		groups []string
		hosts  []zabbix.Host
		calls  int
		fails  bool
	}{
		{"no groups", []string{}, nil, 0, false},
		{"no visible hosts", []string{"31"}, []zabbix.Host{}, 1, false},
		{"missing ID", []string{"31"}, []zabbix.Host{{}}, 1, true},
		{"two hosts", []string{"31", "32"}, []zabbix.Host{{HostID: "5"}, {HostID: "9"}}, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			calls := 0
			client := newMetricClient(t, func(_ context.Context, rpc metricRPC) any {
				calls++
				switch rpc.Method {
				case "host.get":
					return tc.hosts
				case "itemprototype.get":
					if !slices.Equal(rpc.Params.HostIDs, []string{"5", "9"}) {
						t.Error("incorrect prototype host scope")
					}
					return []zabbix.ItemPrototype{}
				}
				return errors.New("unexpected example RPC")
			})
			defer client.CloseIdleConnections()
			rows, err := prototypesForGroups(t.Context(), client, tc.groups)
			if calls != tc.calls || (err != nil) != tc.fails || (rows == nil) != tc.fails {
				t.Fatalf("calls=%d, rows=%v, error=%v", calls, rows, err)
			}
		})
	}
}
