package zabbix

import (
	"encoding/json"
	"strconv"
	"testing"
)

func BenchmarkHostQuery(b *testing.B) {
	p := HostGetParams{HostIDs: []HostID{"1", "2", "3"}, Output: Fields("hostid", "name"), SelectInterfaces: Fields("interfaceid", "type", "main"), SelectItems: Count(), Filter: Filter{"status": Scalar("0")}, Search: Search{"name": Text("switch")}, Limit: 51}
	b.ReportAllocs()
	for b.Loop() {
		args, err := queryArguments("host.get", p)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := json.Marshal(args.body); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHostList(b *testing.B) {
	objects := make([]Host, 50)
	for i := range objects {
		objects[i] = Host{HostID: HostID(strconv.Itoa(i + 1)), Name: "edge-switch", Interfaces: Relation[HostInterface]{Items: []HostInterface{{InterfaceID: "1", IP: "192.0.2.1"}, {InterfaceID: "2", IP: "192.0.2.2"}}}, Items: Relation[Item]{Count: new(uint64(42))}}
	}
	raw, err := json.Marshal(objects)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		rows, err := decodeObjectList[Host](raw)
		if err != nil || len(rows) != len(objects) {
			b.Fatal("host decode failed", err)
		}
	}
}

func BenchmarkMutationIDs(b *testing.B) {
	ids := make([]string, 256)
	for i := range ids {
		ids[i] = strconv.Itoa(i + 1)
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := checkIDs(ids); err != nil {
			b.Fatal(err)
		}
		if err := correspondingIDs(ids, ids); err != nil {
			b.Fatal(err)
		}
	}
}
