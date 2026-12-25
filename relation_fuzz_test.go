package zabbix

import (
	"encoding/json"
	"testing"
)

func TestSelectedObjectRejectsInconsistentState(t *testing.T) {
	t.Parallel()
	if _, err := json.Marshal(SelectedObject[Host]{Value: &Host{HostID: "1"}}); err == nil {
		t.Fatal("unselected object with value was published")
	}
}

func FuzzRelation(f *testing.F) {
	for _, seed := range []string{`[]`, `[{}]`, `[{},null]`, `[{"hostid":"1"},{"hostid":9}]`, `"18446744073709551615"`, `-1`, `0`, `null`, `{}`} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data string) {
		r := Relation[Host]{Items: []Host{{HostID: "original"}}}
		err := json.Unmarshal([]byte(data), &r)
		if err != nil {
			if len(r.Items) != 1 || r.Items[0].HostID != "original" || r.Count != nil {
				t.Fatal("failed decode mutated a relation")
			}
		} else if (r.Items == nil) == (r.Count == nil) {
			t.Fatal("ambiguous decoded relation")
		}
		original := &Host{HostID: "original"}
		s := SelectedObject[Host]{Present: true, Value: original}
		err = json.Unmarshal([]byte(data), &s)
		if !s.Present || err != nil && (s.Value != original || s.Value.HostID != "original") {
			t.Fatal("failed decode mutated a selection")
		}
	})
}
