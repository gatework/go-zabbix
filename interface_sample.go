package zabbix

import (
	"math"
	"time"
)

// OperStatus is the IF-MIB ifOperStatus value. Zero means no observation.
type OperStatus uint8

// The seven states defined by IF-MIB. Unknown is an observed state.
const (
	OperStatusUp             OperStatus = 1
	OperStatusDown           OperStatus = 2
	OperStatusTesting        OperStatus = 3
	OperStatusUnknown        OperStatus = 4
	OperStatusDormant        OperStatus = 5
	OperStatusNotPresent     OperStatus = 6
	OperStatusLowerLayerDown OperStatus = 7
)

// Valid reports whether s is one of the seven IF-MIB states.
func (s OperStatus) Valid() bool { return s >= OperStatusUp && s <= OperStatusLowerLayerDown }

// String returns the IF-MIB name, or an empty string for a missing or invalid value.
func (s OperStatus) String() string {
	if !s.Valid() {
		return ""
	}
	return [...]string{"", "up", "down", "testing", "unknown", "dormant", "notPresent", "lowerLayerDown"}[s]
}

// ParseOperStatus parses a single decimal ifOperStatus code from a Zabbix value.
func ParseOperStatus(value string) (OperStatus, bool) {
	if len(value) != 1 || value[0] < '1' || value[0] > '7' {
		return 0, false
	}
	return OperStatus(value[0] - '0'), true
}

// Valid reports whether k corresponds to a supported IF-MIB key.
func (k InterfaceItemKey) Valid() bool {
	return k.IfIndex > 0 && k.IfIndex <= math.MaxInt32 && k.Role.Valid() &&
		!(k.Role == InterfaceItemOperStatus && k.HighCapacity)
}

// InterfaceBinding fixes the expected owner, item, ifIndex, role and counter width.
type InterfaceBinding struct {
	HostID HostID
	ItemID ItemID
	Key    InterfaceItemKey
}

// InterfaceSample preserves an item's enabled status and support state alongside
// its last known value. A zero At means there is no sample. Otherwise exactly
// one of RateBPS and OperStatus holds a value, including a measured rate of zero.
type InterfaceSample struct {
	Binding    InterfaceBinding
	Status     string
	State      string
	At         time.Time
	RateBPS    *float64
	OperStatus OperStatus
}

// InterfaceSample checks a previously selected binding without performing I/O.
// It reports an absent item as [MetricErrorUnavailable] and conflicting evidence
// as [MetricErrorInvalidData]. A disabled or unsupported item can still have a
// last known value. The caller decides whether it is fresh and usable.
func (o Observation) InterfaceSample(binding InterfaceBinding) (InterfaceSample, error) {
	if !metricIdentifier.MatchString(string(binding.HostID)) || !metricIdentifier.MatchString(string(binding.ItemID)) || !binding.Key.Valid() {
		return InterfaceSample{}, MetricErrorInvalidQuery
	}
	if o.Host.HostID != binding.HostID {
		return InterfaceSample{}, MetricErrorInvalidData
	}
	var item *Item
	for i := range o.Items {
		if o.Items[i].ItemID != binding.ItemID {
			continue
		}
		if item != nil {
			return InterfaceSample{}, MetricErrorInvalidData
		}
		item = &o.Items[i]
	}
	if item == nil {
		return InterfaceSample{}, MetricErrorUnavailable
	}
	key, ok := ParseInterfaceItemKey(item.Key)
	if !ok || key != binding.Key || item.HostID != binding.HostID ||
		!validBinaryFlag(item.Status) || !validBinaryFlag(item.State) {
		return InterfaceSample{}, MetricErrorInvalidData
	}
	pattern := interfaceItemPattern{role: key.Role}
	if !pattern.accepts(MonitoredItem{ValueType: MetricValueType(item.ValueType), Units: RateUnit(item.Units)}) {
		return InterfaceSample{}, MetricErrorInvalidData
	}
	at, sampled, err := item.LatestSampleTime()
	if err != nil {
		return InterfaceSample{}, err
	}
	out := InterfaceSample{Binding: binding, Status: item.Status, State: item.State, At: at}
	if sampled && !out.readValue(item) {
		return InterfaceSample{}, MetricErrorInvalidData
	}
	return out, nil
}

func validBinaryFlag(s string) bool { return s == "0" || s == "1" }

func (s *InterfaceSample) readValue(item *Item) bool {
	if s.Binding.Key.Role == InterfaceItemOperStatus {
		value, ok := ParseOperStatus(item.LastValue)
		s.OperStatus = value
		return ok
	}
	bps, ok := MetricValueType(item.ValueType).sampleBPS(RateUnit(item.Units), item.LastValue)
	if ok {
		s.RateBPS = new(bps)
	}
	return ok
}
