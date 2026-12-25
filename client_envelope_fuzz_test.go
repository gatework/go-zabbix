package zabbix

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

func FuzzDecodeRPCResponse(f *testing.F) {
	for _, seed := range []string{
		`{"jsonrpc":"2.0","id":1,"result":[{"id":"18446744073709551615"}]}`,
		`{"jsonrpc":"2.0","id":1,"error":{"code":-1,"message":"failure","debug":[]}}`,
		`{"jsonrpc":"2.0","id":1,"id":1,"result":true}`,
		`{"jsonrpc":"2.0","ID":1,"result":true}`,
		`{"jsonrpc":"2.0","id":1,"result":null}`,
		`{"jsonrpc":"2.0","id":1,"result":true} {}`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		result, err := decodeRPCResponse(bytes.NewReader(raw), 1)
		_, apiError := errors.AsType[*APIError](err)
		if err != nil && result != nil {
			t.Fatal("failed response returned a result")
		}
		if err != nil && !apiError {
			return
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatalf("accepted an invalid envelope: %v", err)
		}
		var version string
		if json.Unmarshal(fields["jsonrpc"], &version) != nil || version != jsonrpcVersion || string(fields["id"]) != "1" {
			t.Fatal("accepted an uncorrelated response")
		}
		if (fields["result"] != nil) == apiError || (fields["error"] != nil) != apiError {
			t.Fatal("accepted a contradictory response")
		}
		if !apiError && (!bytes.Equal(result, fields["result"]) || string(result) == "null") {
			t.Fatal("result changed or was null")
		}
	})
}
