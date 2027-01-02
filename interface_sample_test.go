package zabbix_test

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/gatework/go-zabbix"
)

func TestParseOperStatus(t *testing.T) {
	t.Parallel()
	for i, tc := range []struct {
		value zabbix.OperStatus
		name  string
	}{
		{zabbix.OperStatusUp, "up"},
		{zabbix.OperStatusDown, "down"},
		{zabbix.OperStatusTesting, "testing"},
		{zabbix.OperStatusUnknown, "unknown"},
		{zabbix.OperStatusDormant, "dormant"},
		{zabbix.OperStatusNotPresent, "notPresent"},
		{zabbix.OperStatusLowerLayerDown, "lowerLayerDown"},
	} {
		got, ok := zabbix.ParseOperStatus(strconv.Itoa(i + 1))
		if !ok || !got.Valid() || got != tc.value || int(got) != i+1 || got.String() != tc.name {
			t.Errorf("ifOperStatus(%d) = %v, %t", i+1, got, ok)
		}
	}
	for _, bad := range []string{"", "0", "8", "01", "1.0", "+1", " 1", "up", "257"} {
		if got, ok := zabbix.ParseOperStatus(bad); ok || got != 0 || got.Valid() || got.String() == "unknown" {
			t.Errorf("ifOperStatus(%q) = %v, %t", bad, got, ok)
		}
	}
}

func sampleSelection() (zabbix.Observation, zabbix.InterfaceBinding) {
	item := rateItem("1", "10")
	item.Key, item.LastNS = "net.if.in[ifHCInOctets.101]", "321"
	o := zabbix.Observation{Host: zabbix.Host{HostID: "1"}, Items: []zabbix.Item{item}}
	key := zabbix.InterfaceItemKey{IfIndex: 101, Role: zabbix.InterfaceItemInbound, HighCapacity: true}
	return o, zabbix.InterfaceBinding{HostID: "1", ItemID: "10", Key: key}
}

func TestObservation_InterfaceSample(t *testing.T) {
	t.Parallel()
	o, b := sampleSelection()
	o.Items = append(o.Items, zabbix.Item{
		HostID: "1", ItemID: "11", Key: "net.if.status[ifOperStatus.101]", ValueType: "3",
		Status: "0", State: "0", LastClock: "3601", LastValue: "4",
	})
	got, err := o.InterfaceSample(b)
	if err != nil || got.Binding != b || got.At != time.Unix(3600, 321).UTC() ||
		got.RateBPS == nil || *got.RateBPS != 16 || got.OperStatus != 0 {
		t.Fatalf("inbound = %+v, %v", got, err)
	}
	o.Items[0].LastValue = "0"
	got, err = o.InterfaceSample(b)
	if err != nil || got.RateBPS == nil || *got.RateBPS != 0 {
		t.Fatalf("observed zero = %+v, %v", got, err)
	}
	b.ItemID, b.Key = "11", zabbix.InterfaceItemKey{IfIndex: 101, Role: zabbix.InterfaceItemOperStatus}
	got, err = o.InterfaceSample(b)
	if err != nil || got.OperStatus != zabbix.OperStatusUnknown || got.RateBPS != nil || got.At.IsZero() {
		t.Fatalf("unknown = %+v, %v", got, err)
	}
	o.Items[1].LastClock, o.Items[1].LastValue = "0", "1"
	got, err = o.InterfaceSample(b)
	if err != nil || got.OperStatus != 0 || got.RateBPS != nil || !got.At.IsZero() {
		t.Fatalf("missing = %+v, %v", got, err)
	}
}

func TestObservation_InterfaceSamplePreservesLastKnownValue(t *testing.T) {
	t.Parallel()
	o, b := sampleSelection()
	b.Key.Role, b.Key.HighCapacity = zabbix.InterfaceItemOutbound, false
	item := &o.Items[0]
	item.Key, item.Units, item.ValueType, item.LastValue = "net.if.out[ifOutOctets.101]", "bps", "0", "2.5"
	for _, flags := range [][2]string{{"1", "0"}, {"0", "1"}, {"1", "1"}} {
		item.Status, item.State = flags[0], flags[1]
		got, err := o.InterfaceSample(b)
		if err != nil || got.Status != flags[0] || got.State != flags[1] || got.RateBPS == nil || *got.RateBPS != 2.5 {
			t.Fatalf("last known value = %+v, %v", got, err)
		}
	}
	item.LastClock, item.LastNS = "", ""
	got, err := o.InterfaceSample(b)
	if err != nil || !got.At.IsZero() || got.RateBPS != nil || got.OperStatus != 0 {
		t.Fatalf("missing rate = %+v, %v", got, err)
	}
}

func TestObservation_InterfaceSampleRejectsAmbiguity(t *testing.T) {
	t.Parallel()
	for name, mutate := range map[string]func(*zabbix.Item){
		"owner":               func(i *zabbix.Item) { i.HostID = "2" },
		"width":               func(i *zabbix.Item) { i.Key = "net.if.in[ifInOctets.101]" },
		"role":                func(i *zabbix.Item) { i.Key = "net.if.out[ifHCOutOctets.101]" },
		"index":               func(i *zabbix.Item) { i.Key = "net.if.in[ifHCInOctets.102]" },
		"key":                 func(i *zabbix.Item) { i.Key = "net.if.in[ifHCInOctets.101,bytes]" },
		"units":               func(i *zabbix.Item) { i.Units = "B" },
		"type":                func(i *zabbix.Item) { i.ValueType = "1" },
		"clock":               func(i *zabbix.Item) { i.LastClock = "0" },
		"status":              func(i *zabbix.Item) { i.Status = "2" },
		"state":               func(i *zabbix.Item) { i.State = "" },
		"empty":               func(i *zabbix.Item) { i.LastValue = "" },
		"infinite":            func(i *zabbix.Item) { i.LastValue = "Inf" },
		"negative":            func(i *zabbix.Item) { i.LastValue = "-1" },
		"fractional unsigned": func(i *zabbix.Item) { i.LastValue = "1.5" },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o, b := sampleSelection()
			mutate(&o.Items[0])
			if got, err := o.InterfaceSample(b); !errors.Is(err, zabbix.MetricErrorInvalidData) || got != (zabbix.InterfaceSample{}) {
				t.Fatalf("bad sample = %+v, %v", got, err)
			}
		})
	}
	o, b := sampleSelection()
	o.Host.HostID = "2"
	if _, err := o.InterfaceSample(b); !errors.Is(err, zabbix.MetricErrorInvalidData) {
		t.Fatalf("wrong observation host = %v", err)
	}
	o.Host.HostID = "1"
	o.Items = append(o.Items, o.Items[0])
	if _, err := o.InterfaceSample(b); !errors.Is(err, zabbix.MetricErrorInvalidData) {
		t.Fatalf("duplicate = %v", err)
	}
	o.Items = nil
	if _, err := o.InterfaceSample(b); !errors.Is(err, zabbix.MetricErrorUnavailable) {
		t.Fatalf("missing = %v", err)
	}
}

func TestObservation_InterfaceSampleRejectsInvalidStatus(t *testing.T) {
	t.Parallel()
	for _, tc := range [][3]string{{"0", "", "1"}, {"3", "bps", "1"}, {"3", "", "8"}, {"3", "", "0"}} {
		o, b := sampleSelection()
		b.Key = zabbix.InterfaceItemKey{IfIndex: 101, Role: zabbix.InterfaceItemOperStatus}
		i := &o.Items[0]
		i.Key, i.ValueType, i.Units, i.LastValue = "net.if.status[ifOperStatus.101]", tc[0], tc[1], tc[2]
		if _, err := o.InterfaceSample(b); !errors.Is(err, zabbix.MetricErrorInvalidData) {
			t.Errorf("status %q = %v", tc, err)
		}
	}
}

func TestObservation_InterfaceSampleRequiresBinding(t *testing.T) {
	t.Parallel()
	o, b := sampleSelection()
	for _, key := range []zabbix.InterfaceItemKey{
		{Role: zabbix.InterfaceItemInbound},
		{IfIndex: math.MaxInt32 + 1, Role: zabbix.InterfaceItemOutbound},
		{IfIndex: 1},
		{IfIndex: 1, Role: zabbix.InterfaceItemOperStatus, HighCapacity: true},
	} {
		b.Key = key
		if _, err := o.InterfaceSample(b); key.Valid() || !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
			t.Errorf("invalid key %+v = %v", key, err)
		}
	}
	o, b = sampleSelection()
	b.ItemID = "010"
	if _, err := o.InterfaceSample(b); !errors.Is(err, zabbix.MetricErrorInvalidQuery) {
		t.Fatalf("noncanonical selection = %v", err)
	}
}

func ExampleObservation_InterfaceSample() {
	obs := zabbix.Observation{Host: zabbix.Host{HostID: "17"}, Items: []zabbix.Item{{
		HostID: "17", ItemID: "21", Key: "net.if.status[ifOperStatus.8]", ValueType: "3",
		Status: "0", State: "0", LastClock: "3600", LastValue: "7",
	}}}
	sample, err := obs.InterfaceSample(zabbix.InterfaceBinding{
		HostID: "17", ItemID: "21", Key: zabbix.InterfaceItemKey{IfIndex: 8, Role: zabbix.InterfaceItemOperStatus},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(sample.At.Unix(), sample.OperStatus)
	// Output: 3600 lowerLayerDown
}
