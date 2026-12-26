package zabbix

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// The regular struct decoder folds field names and merges duplicate keys.
// At the RPC and session boundaries a second spelling is ambiguous, even if
// both values agree. Ignore unrelated extensions (including Zabbix error.debug).
var errAmbiguousField = errors.New("duplicate or incorrectly cased protocol field")

// The decoder validates extensions before invoking UnmarshalJSON. Discard
// their contents without copying potentially large debug payloads.
type ignoredExtension struct{}

func (*ignoredExtension) UnmarshalJSON([]byte) error { return nil }

// decodeProtocolObject consumes one object into a fresh set of destinations.
// Only tracked fields affect the request's identity or outcome. Payloads retain
// their namespace-specific decoding rules.
func decodeProtocolObject(raw []byte, fields map[string]any) error {
	return readProtocolObject(bytes.NewReader(raw), fields)
}

func readProtocolObject(reader io.Reader, fields map[string]any) error {
	dec := json.NewDecoder(reader)
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') {
		return errors.New("expected a protocol object")
	}
	seen := make(map[string]bool, len(fields))
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		name, ok := token.(string)
		if !ok {
			return errors.New("expected a protocol field name")
		}
		dst, known := fields[name]
		if known {
			if seen[name] {
				return errAmbiguousField
			}
			seen[name] = true
		} else {
			for key := range fields {
				if strings.EqualFold(name, key) {
					return errAmbiguousField
				}
			}
			dst = new(ignoredExtension)
		}
		if err := dec.Decode(dst); err != nil {
			return err
		}
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing data after protocol object")
	}
	return nil
}

func decodeRPCResponse(reader io.Reader, requestID int64) (json.RawMessage, error) {
	var version string
	var id *int64
	var result, failure json.RawMessage
	err := readProtocolObject(reader, map[string]any{
		"jsonrpc": &version,
		"id":      &id,
		"result":  &result,
		"error":   &failure,
	})
	if err != nil {
		return nil, err
	}
	if version != jsonrpcVersion {
		return nil, errors.New("invalid json-rpc version")
	}
	if id == nil || *id != requestID {
		return nil, errors.New("invalid json-rpc response id")
	}
	if (len(result) == 0) == (len(failure) == 0) {
		return nil, errors.New("response must contain exactly one result or error")
	}
	if len(failure) != 0 {
		return nil, decodeRPCError(failure)
	}
	if bytes.Equal(result, []byte("null")) {
		return nil, errors.New("null json-rpc result")
	}
	return result, nil
}

func decodeRPCError(raw []byte) error {
	var code *int
	var message *string
	var data string
	err := decodeProtocolObject(raw, map[string]any{
		"code":    &code,
		"message": &message,
		"data":    &data,
	})
	if err != nil {
		return err
	}
	if code == nil || message == nil {
		return errors.New("invalid json-rpc error")
	}
	return &APIError{Code: *code, Message: *message, Data: data}
}

var errResultIdentity = errors.New("invalid, conflicting or duplicate result identity")

func resultError(method string, err error) error {
	if errors.Is(err, errAmbiguousField) || errors.Is(err, errResultIdentity) {
		return requestError(method, ErrorKindProtocol, err)
	}
	return requestError(method, ErrorKindDecode, err)
}
