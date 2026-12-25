package zabbix

import (
	"context"
	"encoding/json"
	"strconv"
)

// HistoryAPI wraps the "history" API namespace.
type HistoryAPI struct{ client *Client }

// History returns the history service.
func (c *Client) History() HistoryAPI { return HistoryAPI{c} }

// HistoryValue is a single historical value. Because Zabbix stores values of
// several types (including binary and JSON) the Value is kept as a
// string regardless of the underlying value type. Log-specific fields are only
// populated for log history (value type 2).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/history/object
type HistoryValue struct {
	ItemID     string `json:"itemid,omitempty"`
	Clock      string `json:"clock,omitempty"`
	Value      string `json:"value,omitempty"`
	NS         string `json:"ns,omitempty"`
	LogEventID string `json:"logeventid,omitempty"`
	Severity   string `json:"severity,omitempty"`
	Source     string `json:"source,omitempty"`
	Timestamp  string `json:"timestamp,omitempty"`
}

// HistoryGetParams are the parameters for history.get. History selects the value
// type of the items being queried (0 float, 1 char, 2 log, 3 unsigned int,
// 4 text, 5 binary, 6 JSON on 8.0). The default is 3. It is a pointer so
// that value type 0 (float) — the most common item type — can be requested
// explicitly rather than being dropped by omitempty.
// HistoryGetParams queries the list form of history.get.
// Output and selectors accept "extend" or []string; only documented selectors accept "count".
type HistoryGetParams struct {
	MaxValueSize *HistoryValueSize `json:"maxValueSize,omitempty"`

	Output                 any            `json:"output,omitempty"`
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	SortField              []string       `json:"sortfield,omitzero"`
	SortOrder              []string       `json:"sortorder,omitzero"`
	Limit                  int            `json:"limit,omitempty"`
	Editable               bool           `json:"editable,omitempty"`
	History                *ItemValueType `json:"history,omitempty"`
	ItemIDs                []string       `json:"itemids,omitzero"`
	HostIDs                []string       `json:"hostids,omitzero"`
	TimeFrom               *int64         `json:"time_from,omitempty"`
	TimeTill               *int64         `json:"time_till,omitempty"`
}

// Get retrieves historical values matching params. Binary and JSON values may be truncated on Zabbix 8.0.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/history/get
func (s HistoryAPI) Get(ctx context.Context, params HistoryGetParams) ([]HistoryValue, error) {
	return getListWithDecoder(ctx, s.client, "history.get", params, decodeHistoryValues)
}

// HistoryCountParams contains the filters for history.get counts.
type HistoryCountParams struct {
	Filter                 map[string]any `json:"filter,omitzero"`
	Search                 map[string]any `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	Editable               bool           `json:"editable,omitempty"`
	History                *ItemValueType `json:"history,omitempty"`
	ItemIDs                []string       `json:"itemids,omitzero"`
	HostIDs                []string       `json:"hostids,omitzero"`
	TimeFrom               *int64         `json:"time_from,omitempty"`
	TimeTill               *int64         `json:"time_till,omitempty"`
}

// Count returns the number of objects matching params.
func (s HistoryAPI) Count(ctx context.Context, params HistoryCountParams) (uint64, error) {
	return getCount(ctx, s.client, "history.get", params)
}

// HistoryValueSize limits a binary or JSON history value on Zabbix 8.0.
// A nil MaxValueSize leaves the server default (64 KiB). FullHistoryValue
// requests the untruncated value. The client's response cap still applies.
type HistoryValueSize int

// FullHistoryValue is encoded as JSON null in maxValueSize.
const FullHistoryValue HistoryValueSize = -1

// MarshalJSON encodes the server's nullable byte limit.
func (s HistoryValueSize) MarshalJSON() ([]byte, error) {
	if s == FullHistoryValue {
		return []byte("null"), nil
	}
	if s < 1 || s > 128<<20 {
		return nil, ValidationError("invalid history value size")
	}
	return strconv.AppendInt(nil, int64(s), 10), nil
}

// Clear deletes history for the listed items.
func (s HistoryAPI) Clear(ctx context.Context, ids ...string) (IDReceipt, error) {
	return deleteIDs(ctx, s.client, "history.clear", "itemids", ids)
}

// HistoryPushParams identifies an item by ID or by host and key.
// Value holds one JSON value and preserves numeric precision.
type HistoryPushParams struct {
	ItemID string          `json:"itemid,omitempty"`
	Host   string          `json:"host,omitempty"`
	Key    string          `json:"key,omitempty"`
	Value  json.RawMessage `json:"value"`
	Clock  *int64          `json:"clock,omitempty"`
	NS     *int            `json:"ns,omitempty"`
}

// HistoryPushResult describes acceptance of one sample, in request order.
// Error contains server text that may include sensitive data.
type HistoryPushResult struct {
	ItemID string `json:"itemid"`
	Error  string `json:"error"`
}

// Push submits samples. An accepted batch can contain individual failures.
func (s HistoryAPI) Push(ctx context.Context, samples ...HistoryPushParams) ([]HistoryPushResult, error) {
	const method = "history.push"
	if len(samples) == 0 {
		return nil, requestError(method, ErrorKindInvalidParams, ValidationError("no samples"))
	}
	for _, p := range samples {
		if (p.ItemID == "" && (p.Host == "" || p.Key == "")) || (p.ItemID != "" && (!positiveDecimalID(p.ItemID) || p.Host != "" || p.Key != "")) || len(p.Value) == 0 || (p.NS != nil && (*p.NS < 0 || *p.NS >= 1e9 || p.Clock == nil)) {
			return nil, requestError(method, ErrorKindInvalidParams, ValidationError("invalid history sample"))
		}
	}
	var result struct {
		Response string `json:"response"`
		Data     []struct {
			ItemID json.RawMessage `json:"itemid"`
			Error  string          `json:"error"`
		} `json:"data"`
	}
	if err := s.client.call(ctx, method, samples, &result); err != nil {
		return nil, err
	}
	if result.Response != "success" || len(result.Data) != len(samples) {
		return nil, requestError(method, ErrorKindProtocol, ValidationError("invalid history push result"))
	}
	rows := make([]HistoryPushResult, len(result.Data))
	for i, sample := range samples {
		data := result.Data[i]
		// Denied samples may omit the ID. A reported ID must always match.
		if data.Error != "" && data.ItemID == nil {
			rows[i].Error = data.Error
			continue
		}
		id, err := decimalMutationID(data.ItemID)
		if err != nil || !positiveDecimalID(id) || (sample.ItemID != "" && canonicalID(id) != canonicalID(sample.ItemID)) {
			return nil, requestError(method, ErrorKindProtocol, ValidationError("unexpected history item id"))
		}
		rows[i] = HistoryPushResult{ItemID: id, Error: data.Error}
	}
	return rows, nil
}
