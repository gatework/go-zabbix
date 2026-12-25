package zabbix

import (
	"encoding/json"
	"slices"
	"testing"
)

func FuzzHistoryValues(f *testing.F) {
	f.Add([]byte(`[{"itemid":"9007199254740993","value":"0","clock":"3600"}]`))
	f.Add([]byte(`[{"itemid":9007199254740993,"value":"17","clock":3600,"ns":1}]`))
	f.Add([]byte(`[{"itemid":1},null]`))
	f.Add([]byte(`[{"itemid":1.25}]`))
	f.Fuzz(func(t *testing.T, data []byte) {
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
