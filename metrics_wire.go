package zabbix

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
)

// SQL returns strings. Elasticsearch returns numeric document fields and
// aggregates. Preserve the token spelling, especially for IDs wider than 53 bits.
type metricScalar struct {
	text string
	set  bool
}

func (v *metricScalar) UnmarshalJSON(data []byte) error {
	var text string
	switch {
	case len(data) == 0:
		return errors.New("empty metric field")
	case data[0] == '"':
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
	case data[0] == '-' || (data[0] >= '0' && data[0] <= '9'):
		// The enclosing json.Unmarshal already validated the number.
		text = string(data)
	default:
		return errors.New("metric field must be a string or number")
	}
	*v = metricScalar{text: text, set: true}
	return nil
}

func (v metricScalar) conflicts(other metricScalar) bool {
	return v.set && other.set && v.text != other.text
}

// SQL returns strings, so its common path uses the standard list decoder.
// Elasticsearch stores numeric item IDs and timestamps. Decode the same
// response with the document shape only on a type mismatch, without a retry.
func decodeHistoryValues(data []byte) ([]HistoryValue, error) {
	rows, err := decodeObjectList[HistoryValue](data)
	if _, mismatch := errors.AsType[*json.UnmarshalTypeError](err); mismatch {
		rows, err = decodeHistoryDocuments(data)
	}
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.ItemID != "" && !positiveDecimalID(row.ItemID) {
			return nil, errors.New("invalid history item id")
		}
	}
	return rows, nil
}

func decodeHistoryDocuments(data []byte) ([]HistoryValue, error) {
	type document struct {
		ItemID     json.Number  `json:"itemid"`
		Clock      json.Number  `json:"clock"`
		Value      metricScalar `json:"value"`
		NS         json.Number  `json:"ns"`
		LogEventID json.Number  `json:"logeventid"`
		Severity   json.Number  `json:"severity"`
		Source     string       `json:"source"`
		Timestamp  json.Number  `json:"timestamp"`
	}
	documents, err := decodeObjectList[document](data)
	if err != nil {
		return nil, err
	}
	rows := make([]HistoryValue, len(documents))
	for i, d := range documents {
		rows[i] = HistoryValue{
			ItemID: d.ItemID.String(), Clock: d.Clock.String(), Value: d.Value.text, NS: d.NS.String(),
			LogEventID: d.LogEventID.String(), Severity: d.Severity.String(), Source: d.Source, Timestamp: d.Timestamp.String(),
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
		ItemID: row.ItemID.text, Clock: row.Clock.text, Num: row.Num.text,
		ValueMin: cmp.Or(row.ValueMin.text, row.MinValue.text),
		ValueAvg: cmp.Or(row.ValueAvg.text, row.AvgValue.text),
		ValueMax: cmp.Or(row.ValueMax.text, row.MaxValue.text),
	}
	return nil
}

// metricReading projects exactly the three fields requested by Metrics.History.
type metricReading struct {
	ItemID string `json:"itemid"`
	Clock  string `json:"clock"`
	Value  string `json:"value"`
}

// Decode SQL rows directly into a compact slice. Numeric Elasticsearch
// documents fall back to the same lossless parser used by History.Get.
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
		if _, mismatch := errors.AsType[*json.UnmarshalTypeError](err); !mismatch {
			return nil, err
		}
		docs, err := decodeHistoryDocuments(data)
		if err != nil {
			return nil, err
		}
		rows = rows[:0]
		for _, d := range docs {
			rows = append(rows, metricReading{ItemID: d.ItemID, Clock: d.Clock, Value: d.Value})
		}
	}
	for _, r := range rows {
		if r.ItemID != "" && !positiveDecimalID(r.ItemID) {
			return nil, errors.New("invalid history item id")
		}
	}
	return rows, nil
}
