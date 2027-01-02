package zabbix

import (
	"context"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Metrics provides bounded device and interface-metric queries.
// The zero value is unusable. Obtain a handle with [Client.Metrics].
type Metrics struct{ client *Client }

// Metrics returns reusable device and traffic monitoring operations.
func (c *Client) Metrics() Metrics { return Metrics{client: c} }

func (m Metrics) check(ctx context.Context) error {
	if ctx == nil || m.client == nil || m.client.httpClient == nil {
		return MetricErrorInvalidQuery
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return m.client.checkCredentials(ctx)
}

func (m Metrics) query[T any](ctx context.Context, query func(context.Context) ([]T, error)) ([]T, error) {
	if err := m.check(ctx); err != nil {
		return nil, err
	}
	rows, err := query(ctx)
	if stateErr := m.check(ctx); stateErr != nil {
		return nil, stateErr
	}
	return rows, err
}

const maxMetricClock = math.MaxInt64 / 1000

// Unix seconds must also be safe to represent as epoch milliseconds in consumers.
func validMetricWindow(from, till int64) bool {
	return from >= 0 && till >= from && till <= maxMetricClock
}

// MonitoredHost is a validated device identity used for monitoring.
type MonitoredHost struct {
	ID                HostID `json:"id"`
	Name              string `json:"name"`
	Host              string `json:"host"`
	Status            string `json:"status"`
	MaintenanceStatus string `json:"maintenanceStatus"`
	MaintenanceType   string `json:"maintenanceType"`
}

// Collecting reports whether monitoring is enabled and maintenance permits
// data collection. An unknown state cannot establish sampling eligibility.
func (h MonitoredHost) Collecting() bool {
	return h.Status == "0" && (h.MaintenanceStatus == "0" ||
		h.MaintenanceStatus == "1" && h.MaintenanceType == "0")
}

// MonitoredHostList is a bounded host search result; HasMore reports truncation.
type MonitoredHostList struct {
	Items   []MonitoredHost `json:"items"`
	HasMore bool            `json:"hasMore"`
}

// RateUnit is the case-sensitive Zabbix unit of a numeric rate.
type RateUnit string

// A byte per second contributes eight bits per second.
const (
	RateUnitBitsPerSecond  RateUnit = "bps"
	RateUnitBytesPerSecond RateUnit = "Bps"
)

// Valid reports whether the SDK can normalize this unit to bits per second.
func (u RateUnit) Valid() bool { return u == RateUnitBitsPerSecond || u == RateUnitBytesPerSecond }

// ParseBPS converts a nonnegative decimal observation to bits per second.
// Missing, malformed and unrepresentable values return false. Zero is valid.
func (u RateUnit) ParseBPS(text string) (float64, bool) {
	if !u.Valid() {
		return 0, false
	}
	return parseRate(text, u.multiplier())
}

func (u RateUnit) multiplier() float64 {
	if u == RateUnitBytesPerSecond {
		return 8
	}
	return 1
}

// MetricValueType is the storage type reported by a monitored item.
// Its zero value is unknown. Only numeric types support metric history.
type MetricValueType string

// Numeric storage types preserve the protocol codes, including explicit "0".
const (
	MetricValueFloat    MetricValueType = "0"
	MetricValueUnsigned MetricValueType = "3"
)

// Numeric reports whether a metric can be read from a numeric history table.
func (v MetricValueType) Numeric() bool {
	return v == MetricValueFloat || v == MetricValueUnsigned
}

// MonitoredItem is a monitoring candidate with its latest observation.
type MonitoredItem struct {
	ID        ItemID          `json:"id"`
	HostID    HostID          `json:"hostId"`
	Name      string          `json:"name"`
	Key       string          `json:"key"`
	Units     RateUnit        `json:"units"`
	ValueType MetricValueType `json:"-"`
	Status    string          `json:"-"`
	State     string          `json:"-"`
	LastValue string          `json:"-"`
	LastClock int64           `json:"-"`
	LastNS    int64           `json:"-"`
}

// IsRateFor reports whether the enabled numeric item measures a rate on hostID.
// Both IDs must satisfy the same requirements as a [RateBinding].
// Unsupported state is checked separately when fetching traffic.
func (i MonitoredItem) IsRateFor(hostID HostID) bool {
	binding := RateBinding{HostID: hostID, ItemID: i.ID}
	return i.HostID == hostID && binding.valid() && i.ValueType.Numeric() && i.Status == "0" && i.Units.Valid()
}

// MonitoredItemList is a bounded rate-item search result.
type MonitoredItemList struct {
	Items   []MonitoredItem `json:"items"`
	HasMore bool            `json:"hasMore"`
}

// MetricSample is an observed history value at a Unix-second timestamp.
type MetricSample struct {
	Clock int64  `json:"clock"`
	Value string `json:"value"`
}

// MetricTrend is an hourly aggregate; Max is distinct from Avg.
type MetricTrend struct {
	Clock int64  `json:"clock"`
	Avg   string `json:"avg"`
	Max   string `json:"max"`
	Count int64  `json:"count"`
}

var metricIdentifier = regexp.MustCompile(`^[1-9][0-9]{0,31}$`)

func validMetricText(value string, maxLength int) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) <= maxLength && !strings.ContainsRune(value, 0)
}

func metricItemOutput() Selection {
	return Fields("itemid", "hostid", "name", "key_", "units", "value_type", "status", "state", "lastvalue", "lastclock", "lastns")
}
