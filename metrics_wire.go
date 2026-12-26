package zabbix

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"strconv"
	"unicode/utf8"
)

// SQL returns strings. Elasticsearch returns numeric document fields and
// aggregates. Preserve the token spelling, especially for IDs wider than 53 bits.
type metricScalar struct {
	text string
	set  bool
}

func (v *metricScalar) UnmarshalJSON(data []byte) error {
	token, err := metricToken(data, v.set)
	if err != nil {
		return err
	}
	*v = metricScalar{text: string(token), set: true}
	return nil
}

// The enclosing decoder has already checked JSON syntax. Borrow plain
// decimals for immediate parsing instead of allocating one decoder per field.
func metricToken(data []byte, seen bool) ([]byte, error) {
	switch {
	case seen:
		return nil, errAmbiguousField
	case len(data) == 0:
		return nil, errors.New("empty metric field")
	case data[0] == '"':
		if len(data) >= 2 && bytes.IndexByte(data, '\\') < 0 && utf8.Valid(data) {
			return data[1 : len(data)-1], nil
		}
		var decoded string
		if err := json.Unmarshal(data, &decoded); err != nil {
			return nil, err
		}
		return []byte(decoded), nil
	case data[0] == '-' || (data[0] >= '0' && data[0] <= '9'):
		return data, nil
	default:
		return nil, errors.New("metric field must be a string or number")
	}
}

func (v metricScalar) conflicts(other metricScalar) bool {
	return v.set && other.set && v.text != other.text
}

// A log source is always textual, including Elasticsearch documents.
type historySource struct{ metricScalar }

func (s *historySource) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || data[0] != '"' {
		return errors.New("expected textual history source")
	}
	return s.metricScalar.UnmarshalJSON(data)
}

func decodeHistoryValues(data []byte) ([]HistoryValue, error) {
	type document struct {
		ItemID     metricScalar  `json:"itemid"`
		Clock      metricScalar  `json:"clock"`
		Value      metricScalar  `json:"value"`
		NS         metricScalar  `json:"ns"`
		LogEventID metricScalar  `json:"logeventid"`
		Severity   metricScalar  `json:"severity"`
		Source     historySource `json:"source"`
		Timestamp  metricScalar  `json:"timestamp"`
	}
	documents, err := decodeObjectList[document](data)
	if err != nil {
		return nil, err
	}
	rows := make([]HistoryValue, len(documents))
	for i, d := range documents {
		if d.ItemID.set && !positiveDecimalID(d.ItemID.text) {
			return nil, errors.New("invalid history item id")
		}
		rows[i] = HistoryValue{
			ItemID: ItemID(d.ItemID.text), Clock: d.Clock.text, Value: d.Value.text, NS: d.NS.text,
			LogEventID: d.LogEventID.text, Severity: d.Severity.text, Source: d.Source.text, Timestamp: d.Timestamp.text,
		}
	}
	return rows, nil
}

// UnmarshalJSON normalizes the SQL and Elasticsearch variants of trend.get.
// When both field spellings are present, inconsistent values fail atomically.
func (t *Trend) UnmarshalJSON(data []byte) error {
	var row struct {
		ItemID   metricScalar `json:"itemid"`
		Clock    metricScalar `json:"clock"`
		Num      metricScalar `json:"num"`
		ValueMin metricScalar `json:"value_min"`
		ValueAvg metricScalar `json:"value_avg"`
		ValueMax metricScalar `json:"value_max"`
		MinValue metricScalar `json:"min_value"`
		AvgValue metricScalar `json:"avg_value"`
		MaxValue metricScalar `json:"max_value"`
	}
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return errors.New("expected a trend object")
	}
	if err := json.Unmarshal(data, &row); err != nil {
		return err
	}
	if row.ItemID.set && !positiveDecimalID(row.ItemID.text) {
		return errors.New("invalid trend item id")
	}
	if row.ValueMin.conflicts(row.MinValue) || row.ValueAvg.conflicts(row.AvgValue) || row.ValueMax.conflicts(row.MaxValue) {
		return errors.New("conflicting trend aggregate fields")
	}
	*t = Trend{
		ItemID: ItemID(row.ItemID.text), Clock: row.Clock.text, Num: row.Num.text,
		ValueMin: cmp.Or(row.ValueMin.text, row.MinValue.text),
		ValueAvg: cmp.Or(row.ValueAvg.text, row.AvgValue.text),
		ValueMax: cmp.Or(row.ValueMax.text, row.MaxValue.text),
	}
	return nil
}

// metricReading projects exactly the three fields requested by Metrics.History.
type metricReading struct {
	ItemID metricScalar `json:"itemid"`
	Clock  metricClock  `json:"clock"`
	Value  metricScalar `json:"value"`
}

// The compact projection needs seconds only. Keep malformed clocks as
// invalid data for Metrics.History, which also checks item ownership.
type metricClock struct {
	seconds int64
	set     bool
}

func (c *metricClock) UnmarshalJSON(data []byte) error {
	token, err := metricToken(data, c.set)
	if err != nil {
		return err
	}
	seconds, err := strconv.ParseInt(string(token), 10, 64)
	if err != nil {
		seconds = -1
	}
	*c = metricClock{seconds: seconds, set: true}
	return nil
}

// One pass handles both SQL and Elasticsearch without per-row decoders.
func decodeMetricReadings(data []byte) ([]metricReading, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '[' {
		return nil, errors.New("expected history array")
	}
	var rows []metricReading
	var err error
	if bytes.Contains(data, []byte("null")) {
		// Unmarshaling null into a struct silently produces a zero row.
		// Check element shapes even beyond the truncation probe.
		rows, err = decodeObjectList[metricReading](data)
	} else {
		// This is a capacity hint only, independent of the result length.
		rows = make([]metricReading, 0, min(12001, bytes.Count(data, []byte{'{'})))
		err = json.Unmarshal(data, &rows)
	}
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.ItemID.set && !positiveDecimalID(r.ItemID.text) {
			return nil, errors.New("invalid history item id")
		}
	}
	return rows, nil
}
