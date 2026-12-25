package zabbix

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// Replay the same 12,001 observations without socket or fixture setup costs.
func BenchmarkMetricsHistory(b *testing.B) {
	rows := make([]HistoryValue, 12001)
	for i := range rows {
		rows[i] = HistoryValue{
			ItemID: "42001", Clock: strconv.Itoa(1793012400 - i), Value: strconv.Itoa(i % 4096),
		}
	}
	data, err := json.Marshal(rows)
	if err != nil {
		b.Fatal(err)
	}
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		var req struct{ ID int64 }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return nil, err
		}
		header := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":`, req.ID)
		body := io.MultiReader(strings.NewReader(header), bytes.NewReader(data), strings.NewReader("}"))
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body)}, nil
	})
	client, err := New("https://example.invalid", Version74, WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for b.Loop() {
		values, partial, err := client.Metrics().History(b.Context(), "42001", "3", 1793000400, 1793012400)
		if err != nil || !partial || len(values) != len(rows) {
			b.Fatal("unexpected history result", err)
		}
	}
}
