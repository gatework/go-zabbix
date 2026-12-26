package zabbix

import (
	"context"
	"encoding/json"
	"errors"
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
	ItemID     ItemID `json:"itemid,omitempty"`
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
// Use Fields or Extend for projections. RelationSelection also supports Count.
type HistoryGetParams struct {
	MaxValueSize *HistoryValueSize `json:"maxValueSize,omitempty"`

	Output                 Selection      `json:"output,omitzero"`
	Filter                 Filter         `json:"filter,omitzero"`
	Search                 Search         `json:"search,omitzero"`
	SearchByAny            bool           `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled bool           `json:"searchWildcardsEnabled,omitempty"`
	StartSearch            bool           `json:"startSearch,omitempty"`
	ExcludeSearch          bool           `json:"excludeSearch,omitempty"`
	SortField              []string       `json:"sortfield,omitzero"`
	SortOrder              []string       `json:"sortorder,omitzero"`
	Limit                  int            `json:"limit,omitempty"`
	Editable               bool           `json:"editable,omitempty"`
	History                *ItemValueType `json:"history,omitempty"`
	ItemIDs                []ItemID       `json:"itemids,omitzero"`
	HostIDs                []HostID       `json:"hostids,omitzero"`
	TimeFrom               *int64         `json:"time_from,omitempty"`
	TimeTill               *int64         `json:"time_till,omitempty"`
}

// Get retrieves historical values matching params. Binary and JSON values may be truncated on Zabbix 8.0.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/history/get
func (s HistoryAPI) Get(ctx context.Context, params HistoryGetParams) ([]HistoryValue, error) {
	return getListWithDecoder(ctx, s.client, "history.get", params, decodeHistoryValues)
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
func (s HistoryAPI) Clear(ctx context.Context, ids ...ItemID) (IDReceipt[ItemID], error) {
	return deleteIDs(ctx, s.client, "history.clear", "itemids", ids)
}

// HistoryTarget identifies one destination for a historical observation.
// Use ByItemID or ByHostKey. The zero value has no destination.
type HistoryTarget struct {
	itemID    ItemID
	host, key string
}

// ByItemID addresses an item by its Zabbix identity.
func ByItemID(id ItemID) HistoryTarget { return HistoryTarget{itemID: id} }

// ByHostKey addresses an item by technical host name and item key.
func ByHostKey(host, key string) HistoryTarget { return HistoryTarget{host: host, key: key} }

// HistoryPushParams submits one JSON value without numeric conversion.
// Nanoseconds require an explicit clock, including the Unix epoch.
type HistoryPushParams struct {
	Target HistoryTarget   `json:"-"`
	Value  json.RawMessage `json:"value"`
	Clock  *int64          `json:"clock,omitempty"`
	NS     *int            `json:"ns,omitempty"`
}

// MarshalJSON flattens just the chosen identity into the sample.
func (p HistoryPushParams) MarshalJSON() ([]byte, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	type sample HistoryPushParams
	return json.Marshal(struct {
		sample

		ItemID ItemID `json:"itemid,omitempty"`
		Host   string `json:"host,omitempty"`
		Key    string `json:"key,omitempty"`
	}{sample(p), p.Target.itemID, p.Target.host, p.Target.key})
}

func (p HistoryPushParams) validate() error {
	target := p.Target
	if target.itemID != "" {
		if !positiveDecimalID(target.itemID) {
			return ValidationError("invalid history item id")
		}
	} else if target.host == "" || target.key == "" {
		return ValidationError("history requires an item id or host and key")
	}
	if !json.Valid(p.Value) {
		return ValidationError("history requires a JSON value")
	}
	if p.NS != nil && (*p.NS < 0 || *p.NS >= 1e9 || p.Clock == nil) {
		return ValidationError("invalid nanoseconds or missing clock")
	}
	return nil
}

// HistoryPushResult describes acceptance of one sample, in request order.
// Error contains server text that may include sensitive data.
type HistoryPushResult struct {
	ItemID ItemID `json:"itemid"`
	Error  string `json:"error"`
}

// Push submits samples. An accepted batch can contain individual failures.
func (s HistoryAPI) Push(ctx context.Context, samples ...HistoryPushParams) ([]HistoryPushResult, error) {
	const method = "history.push"
	if len(samples) == 0 {
		return nil, requestError(method, ErrorKindInvalidParams, ValidationError("no samples"))
	}
	for _, p := range samples {
		if err := p.validate(); err != nil {
			return nil, requestError(method, ErrorKindInvalidParams, err)
		}
	}
	var raw json.RawMessage
	if err := s.client.call(ctx, method, samples, &raw); err != nil {
		return nil, err
	}
	var response string
	var dataRows []json.RawMessage
	if err := decodeProtocolObject(raw, map[string]any{"response": &response, "data": &dataRows}); err != nil {
		return nil, resultError(method, err)
	}
	if response != "success" || len(dataRows) != len(samples) {
		return nil, requestError(method, ErrorKindProtocol, errors.New("invalid history push result"))
	}
	rows := make([]HistoryPushResult, len(dataRows))
	for i, sample := range samples {
		var data struct {
			ItemID json.RawMessage
			Error  json.RawMessage
		}
		if err := decodeProtocolObject(dataRows[i], map[string]any{"itemid": &data.ItemID, "error": &data.Error}); err != nil {
			return nil, resultError(method, err)
		}
		var failure string
		if data.Error != nil {
			if err := json.Unmarshal(data.Error, &failure); err != nil || failure == "" {
				return nil, requestError(method, ErrorKindProtocol, errors.New("invalid history failure"))
			}
		}
		// Denied samples may omit the ID. A reported ID must always match.
		if failure != "" && data.ItemID == nil {
			rows[i].Error = failure
			continue
		}
		id, err := decimalMutationID(data.ItemID)
		if err != nil || !positiveDecimalID(id) || (sample.Target.itemID != "" && canonicalID(id) != canonicalID(sample.Target.itemID)) {
			return nil, requestError(method, ErrorKindProtocol, errors.New("unexpected history item id"))
		}
		rows[i] = HistoryPushResult{ItemID: ItemID(id), Error: failure}
	}
	return rows, nil
}
