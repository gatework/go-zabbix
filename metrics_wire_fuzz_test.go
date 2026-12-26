package zabbix

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"
)

func FuzzHistoryValues(f *testing.F) {
	f.Add([]byte(`[{"itemid":"9007199254740993","value":"0","clock":"3600"}]`))
	f.Add([]byte(`[{"itemid":9007199254740993,"value":"17","clock":3600,"ns":1}]`))
	f.Add([]byte(`[{"itemid":1},null]`))
	f.Add([]byte(`[{"itemid":"1","clock":"123","value":"null"},null]`))
	f.Add([]byte(`[{"itemid":"1","value":"{","clock":"0"},{"itemid":2,"value":1.2e3,"clock":1}]`))
	f.Add([]byte(`[{"itemid":1.25}]`))
	f.Fuzz(func(t *testing.T, data []byte) {
		readings, readErr := decodeMetricReadings(data)
		if readErr != nil && readings != nil {
			t.Fatal("failed metric decode returned partial rows")
		}
		rows, err := decodeHistoryValues(data)
		if err != nil {
			if rows != nil {
				t.Fatal("failed history decode returned partial rows")
			}
			return
		}
		if rows == nil {
			t.Fatal("successful history decode returned a nil list")
		}
		if readErr != nil || readings == nil || len(readings) != len(rows) {
			t.Fatalf("compact projection of a valid response failed: %v", readErr)
		}
		for i, r := range rows {
			seconds, parseErr := strconv.ParseInt(r.Clock, 10, 64)
			got := readings[i]
			if (parseErr == nil && (!got.Clock.set || got.Clock.seconds != seconds)) ||
				(parseErr != nil && got.Clock.set && got.Clock.seconds >= 0) ||
				ItemID(got.ItemID.text) != r.ItemID || got.Value.text != r.Value {
				t.Fatal("compact projection changed a history sample")
			}
		}
		encoded, err := json.Marshal(rows)
		if err != nil {
			t.Fatal(err)
		}
		roundTrip, err := decodeHistoryValues(encoded)
		if err != nil || !slices.Equal(rows, roundTrip) {
			t.Fatalf("canonical history failed to round-trip: %v", err)
		}
	})
}
