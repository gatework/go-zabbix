package zabbix_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatework/go-zabbix"
)

type metricRPC struct {
	ID     int64
	Method string
	Params struct {
		HostIDs     []string
		ItemIDs     []string
		Search      map[string]string
		SearchByAny bool
		Limit       int
		TimeFrom    int64 `json:"time_from"`
		TimeTill    int64 `json:"time_till"`
	}
}

// Use an in-memory HTTP transport for deterministic cancellation tests.
type metricTransport func(ctx context.Context, rpc metricRPC) any

func (respond metricTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	var rpc metricRPC
	if err := json.NewDecoder(r.Body).Decode(&rpc); err != nil {
		return nil, err
	}
	result := respond(r.Context(), rpc)
	if err, ok := result.(error); ok {
		return nil, err
	}
	w := httptest.NewRecorder()
	if err := json.NewEncoder(w).Encode(map[string]any{"id": rpc.ID, "jsonrpc": "2.0", "result": result}); err != nil {
		return nil, err
	}
	return w.Result(), nil
}

func newMetricClient(t *testing.T, respond metricTransport) *zabbix.Client {
	t.Helper()
	client, err := zabbix.New("https://example.invalid/api_jsonrpc.php",
		zabbix.WithHTTPClient(&http.Client{Transport: respond}),
		zabbix.WithAPIToken("fixture-token"),
	)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func rateItem(hostID, itemID string) zabbix.Item {
	return zabbix.Item{
		HostID: hostID, ItemID: itemID, Name: "rate", Key: "net.if.in", Units: "Bps",
		ValueType: "3", Status: "0", State: "0", LastClock: "3600", LastValue: "2",
	}
}
