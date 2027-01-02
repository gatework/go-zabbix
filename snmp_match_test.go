package zabbix

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"testing"
)

const snmpMatchQuery = `{"hostids":["17"],"filter":{"type":2},"limit":65,"output":["hostid","interfaceid","type","useip","ip"]}`

func TestHostInterfaceAPI_MatchSNMP(t *testing.T) {
	t.Parallel()
	const result = `[
		{"hostid":"17","interfaceid":"11","type":"2","useip":"1","ip":"192.0.2.1"},
		{"hostid":"17","interfaceid":"12","type":"2","useip":"0","ip":"192.0.2.1"},
		{"hostid":"17","interfaceid":"13","type":"2","useip":"1","ip":"::ffff:c000:201"},
		{"hostid":"17","interfaceid":"14","type":"2","useip":"1","ip":"2001:0db8:0::a"}
	]`
	for _, v := range []Version{Version74, Version80} {
		t.Run(string(v), func(t *testing.T) {
			t.Parallel()
			api := versionedQueryFixture(t, v, "hostinterface.get", snmpMatchQuery, result).HostInterface()
			for _, tc := range []struct {
				ip             string
				matches, other []HostInterfaceID
			}{
				{"::ffff:192.0.2.1", []HostInterfaceID{"11", "13"}, []HostInterfaceID{"12", "14"}},
				{"2001:db8::a", []HostInterfaceID{"14"}, []HostInterfaceID{"11", "12", "13"}},
				{"192.0.2.7", []HostInterfaceID{}, []HostInterfaceID{"11", "12", "13", "14"}},
			} {
				got, err := api.MatchSNMP(t.Context(), "17", netip.MustParseAddr(tc.ip))
				if err != nil || got.Matching == nil || !slices.Equal(got.Matching, tc.matches) || !slices.Equal(got.Other, tc.other) {
					t.Fatalf("address %s = %+v, %v", tc.ip, got, err)
				}
			}
			empty := versionedQueryFixture(t, v, "hostinterface.get", snmpMatchQuery, "[]")
			got, err := empty.HostInterface().MatchSNMP(t.Context(), "17", netip.MustParseAddr("192.0.2.1"))
			if err != nil || got.Matching == nil || got.Other == nil || len(got.Matching)+len(got.Other) != 0 {
				t.Fatalf("no SNMP endpoints = %+v, %v", got, err)
			}
		})
	}
}

func TestHostInterfaceAPI_MatchSNMPRejectsInvalidRows(t *testing.T) {
	t.Parallel()
	const row = `{"hostid":"17","interfaceid":"11","type":"2","useip":"1","ip":"192.0.2.1"}`
	second := strings.Replace(row, `"11"`, `"12"`, 1)
	for name, bad := range map[string]string{
		"duplicate": row,
		"host":      strings.Replace(second, `"17"`, `"18"`, 1),
		"id":        strings.Replace(second, `"12"`, `"012"`, 1),
		"protocol":  strings.Replace(second, `"2"`, `"1"`, 1),
		"mode":      strings.Replace(second, `"1"`, `"2"`, 1),
		"malformed": strings.Replace(second, "192.0.2.1", "not-an-ip", 1),
		"scoped":    strings.Replace(second, "192.0.2.1", "fe80::a%en0", 1),
		"ambiguous": strings.Replace(second, `"17"`, `"17","HostID":"17"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := queryFixtureClient(t, "hostinterface.get", snmpMatchQuery, "["+row+","+bad+"]")
			got, err := c.HostInterface().MatchSNMP(t.Context(), "17", netip.MustParseAddr("192.0.2.1"))
			if err == nil || got.Matching != nil || got.Other != nil {
				t.Fatalf("invalid response = %+v, %v", got, err)
			}
		})
	}
	rows := make([]string, 65)
	for i := range rows {
		rows[i] = strings.Replace(row, `"11"`, fmt.Sprintf(`"%d"`, i+1), 1)
	}
	c := queryFixtureClient(t, "hostinterface.get", snmpMatchQuery, "["+strings.Join(rows, ",")+"]")
	got, err := c.HostInterface().MatchSNMP(t.Context(), "17", netip.MustParseAddr("192.0.2.1"))
	if !errors.Is(err, MetricErrorInvalidData) || got.Matching != nil || got.Other != nil {
		t.Fatalf("truncated response = %+v, %v", got, err)
	}
}

func TestHostInterfaceAPI_MatchSNMPRequiresScope(t *testing.T) {
	t.Parallel()
	c := queryFixtureClient(t, "unexpected request", "{}", "[]")
	for _, tc := range []struct{ host, ip string }{
		{"", "192.0.2.1"}, {"0", "192.0.2.1"}, {"01", "192.0.2.1"}, {"1", ""},
		{"1", "fe80::1%en0"}, {"1", "::"}, {"1", "::ffff:0.0.0.0"}, {"1", "224.0.0.1"},
	} {
		addr, _ := netip.ParseAddr(tc.ip)
		if _, err := c.HostInterface().MatchSNMP(t.Context(), HostID(tc.host), addr); !errors.Is(err, MetricErrorInvalidQuery) {
			t.Errorf("invalid query %+v = %v", tc, err)
		}
	}
}

func ExampleHostInterfaceAPI_MatchSNMP() {
	client, err := New("https://monitor.example/api_jsonrpc.php", Version80, WithAPIToken("configured-api-token"))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	endpoints, err := client.HostInterface().MatchSNMP(context.Background(), "17", netip.MustParseAddr("192.0.2.1"))
	if err != nil {
		panic(err)
	}
	fmt.Println(endpoints.Matching, endpoints.Other)
}
