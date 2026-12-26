package zabbix

import (
	"context"
	"encoding/json"
	"errors"
)

// SLAAPI wraps the "sla" API namespace.
type SLAAPI struct{ client *Client }

// SLA returns the sla service.
func (c *Client) SLA() SLAAPI { return SLAAPI{c} }

// SLA object (Zabbix 7.x).
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/object
type SLA struct {
	SLAID             SLAID                         `json:"slaid,omitempty"`
	Name              string                        `json:"name,omitempty"`
	Period            string                        `json:"period,omitempty"`
	SLO               string                        `json:"slo,omitempty"`
	EffectiveDate     string                        `json:"effective_date,omitempty"`
	Timezone          string                        `json:"timezone,omitempty"`
	Status            string                        `json:"status,omitempty"`
	Description       string                        `json:"description,omitempty"`
	ServiceTags       Relation[SLAServiceTag]       `json:"service_tags,omitzero"`
	Schedule          Relation[SLASchedule]         `json:"schedule,omitzero"`
	ExcludedDowntimes Relation[SLAExcludedDowntime] `json:"excluded_downtimes,omitzero"`
}

// SLAServiceTag associates services with an SLA by tag.
type SLAServiceTag struct {
	Tag      string `json:"tag,omitempty"`
	Operator string `json:"operator,omitempty"`
	Value    string `json:"value,omitempty"`
}

// SLASchedule defines a weekly schedule period for an SLA.
type SLASchedule struct {
	PeriodFrom string `json:"period_from,omitempty"`
	PeriodTo   string `json:"period_to,omitempty"`
}

// SLAExcludedDowntime is a planned downtime excluded from SLA calculation.
type SLAExcludedDowntime struct {
	Name       string `json:"name,omitempty"`
	PeriodFrom string `json:"period_from,omitempty"`
	PeriodTo   string `json:"period_to,omitempty"`
}

// SLAGetParams are the parameters for sla.get.
// SLAGetParams queries the list form of sla.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type SLAGetParams struct {
	Output                  Selection         `json:"output,omitzero"`
	Filter                  Filter            `json:"filter,omitzero"`
	Search                  Search            `json:"search,omitzero"`
	SearchByAny             bool              `json:"searchByAny,omitempty"`
	SearchWildcardsEnabled  bool              `json:"searchWildcardsEnabled,omitempty"`
	StartSearch             bool              `json:"startSearch,omitempty"`
	ExcludeSearch           bool              `json:"excludeSearch,omitempty"`
	SortField               []string          `json:"sortfield,omitzero"`
	SortOrder               []string          `json:"sortorder,omitzero"`
	Limit                   int               `json:"limit,omitempty"`
	Editable                bool              `json:"editable,omitempty"`
	SLAIDs                  []SLAID           `json:"slaids,omitzero"`
	ServiceIDs              []ServiceID       `json:"serviceids,omitzero"`
	SelectSchedule          RelationSelection `json:"selectSchedule,omitempty"`
	SelectExcludedDowntimes RelationSelection `json:"selectExcludedDowntimes,omitempty"`
	SelectServiceTags       RelationSelection `json:"selectServiceTags,omitempty"`
}

// Get retrieves SLAs matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/get
func (s SLAAPI) Get(ctx context.Context, params SLAGetParams) ([]SLA, error) {
	return getList[SLA](ctx, s.client, "sla.get", params)
}

// Count returns the number of objects matching params.
func (s SLAAPI) Count(ctx context.Context, params SLACountParams) (uint64, error) {
	return getCount(ctx, s.client, "sla.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s SLAAPI) GetMap(ctx context.Context, params SLAGetParams) (map[SLAID]SLA, error) {
	return getMap[SLAID, SLA](ctx, s.client, "sla.get", "slaid", params)
}

// Create creates SLAs and returns the new SLA ids.
func (s SLAAPI) Create(ctx context.Context, items ...SLACreateParams) (IDReceipt[SLAID], error) {
	return mutateIDs[SLAID](ctx, s.client, "sla.create", "slaids", items)
}

// Update updates SLAs and returns the affected SLA ids.
func (s SLAAPI) Update(ctx context.Context, items ...SLAUpdateParams) (IDReceipt[SLAID], error) {
	return updateIDs[SLAID](ctx, s.client, "sla.update", "slaids", items)
}

// Delete deletes SLAs by id and returns the deleted SLA ids.
func (s SLAAPI) Delete(ctx context.Context, ids ...SLAID) (IDReceipt[SLAID], error) {
	return deleteIDs(ctx, s.client, "sla.delete", "slaids", ids)
}

// SLAGetSLIParams are the parameters for sla.getsli.
// Nil ServiceIDs selects all matching services; an empty slice selects none.
// Nil period bounds use server defaults; pointers preserve Unix timestamp zero.
// Zabbix 7.4 CSla::getSli defaults these fields to null and forwards serviceids.
type SLAGetSLIParams struct {
	SLAID      SLAID       `json:"slaid"`
	ServiceIDs []ServiceID `json:"serviceids,omitzero"`
	Periods    int         `json:"periods,omitempty"`
	PeriodFrom *int64      `json:"period_from,omitempty"`
	PeriodTo   *int64      `json:"period_to,omitempty"`
}

// SLIResult contains the reporting periods, service IDs, and corresponding SLI
// values. SLI is indexed first by Periods and then by ServiceIDs. If either list
// is empty, SLI is empty.
type SLIResult struct {
	Periods    []SLIPeriod  `json:"periods"`
	ServiceIDs []ServiceID  `json:"serviceids"`
	SLI        [][]SLIValue `json:"sli"`
}

// SLIPeriod is a reporting interval with an inclusive start and exclusive end.
type SLIPeriod struct {
	PeriodFrom int64 `json:"period_from"`
	PeriodTo   int64 `json:"period_to"`
}

// SLIValue contains the measured availability and error budget for one service
// in one reporting period. SLI may be -1 when availability cannot be calculated;
// ErrorBudget may be negative when the service has exceeded its error budget.
type SLIValue struct {
	Uptime            int64                 `json:"uptime"`
	Downtime          int64                 `json:"downtime"`
	SLI               float64               `json:"sli"`
	ErrorBudget       int64                 `json:"error_budget"`
	ExcludedDowntimes []SLIExcludedDowntime `json:"excluded_downtimes"`
}

// SLIExcludedDowntime identifies a planned downtime excluded from a reported SLI.
type SLIExcludedDowntime struct {
	Name       string `json:"name"`
	PeriodFrom int64  `json:"period_from"`
	PeriodTo   int64  `json:"period_to"`
}

// GetSLI returns SLI (service level indicator) data for an SLA.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/sla/getsli
func (s SLAAPI) GetSLI(ctx context.Context, params SLAGetSLIParams) (*SLIResult, error) {
	if !positiveDecimalID(params.SLAID) || len(params.ServiceIDs) > 0 && checkIDs(params.ServiceIDs) != nil {
		return nil, requestError("sla.getsli", ErrorKindInvalidParams, ValidationError("invalid SLA or service identity"))
	}
	if params.Periods < 0 || params.Periods > 100 || !validSLIBound(params.PeriodFrom) || !validSLIBound(params.PeriodTo) {
		return nil, requestError("sla.getsli", ErrorKindInvalidParams, ValidationError("invalid SLI reporting bounds"))
	}
	// CSla::getSli derives serviceids from PHP array keys, which can encode IDs
	// as JSON integers. RawMessage avoids converting those IDs through float64.
	// Pointer scalars and non-nil arrays distinguish missing fields from zero.
	var raw json.RawMessage
	if err := s.client.call(ctx, "sla.getsli", params, &raw); err != nil {
		return nil, err
	}
	var wire sliResponse
	if err := decodeProtocolObject(raw, map[string]any{
		"periods": &wire.Periods, "sli": &wire.SLI, "serviceids": &wire.ServiceIDs,
	}); err != nil {
		return nil, resultError("sla.getsli", err)
	}
	return wire.result(params)
}

func validSLIBound(bound *int64) bool {
	return bound == nil || *bound >= 0 && *bound <= 2147483647
}

type sliResponse struct {
	Periods    []*sliPeriod
	ServiceIDs []json.RawMessage
	SLI        [][]*sliValue
}

type sliPeriod struct{ from, to *int64 }

func (p *sliPeriod) UnmarshalJSON(raw []byte) error {
	return decodeProtocolObject(raw, map[string]any{"period_from": &p.from, "period_to": &p.to})
}

func (p *sliPeriod) valid() bool {
	return p != nil && p.from != nil && p.to != nil && *p.from < *p.to
}

type sliDowntime struct {
	interval sliPeriod
	name     *string
}

func (d *sliDowntime) UnmarshalJSON(raw []byte) error {
	return decodeProtocolObject(raw, map[string]any{
		"name": &d.name, "period_from": &d.interval.from, "period_to": &d.interval.to,
	})
}

type sliValue struct {
	uptime, downtime, budget *int64
	sli                      *float64
	excluded                 []*sliDowntime
}

func (v *sliValue) UnmarshalJSON(raw []byte) error {
	return decodeProtocolObject(raw, map[string]any{
		"uptime": &v.uptime, "downtime": &v.downtime, "error_budget": &v.budget,
		"sli": &v.sli, "excluded_downtimes": &v.excluded,
	})
}

func (v *sliValue) result() (SLIValue, error) {
	if v == nil || v.uptime == nil || v.downtime == nil || v.budget == nil || v.sli == nil || v.excluded == nil {
		return SLIValue{}, errors.New("sli value is missing required fields")
	}
	if *v.uptime < 0 || *v.downtime < 0 || (*v.sli != -1 && (*v.sli < 0 || *v.sli > 100)) {
		return SLIValue{}, errors.New("invalid sli duration or percentage")
	}
	out := SLIValue{Uptime: *v.uptime, Downtime: *v.downtime, SLI: *v.sli, ErrorBudget: *v.budget,
		ExcludedDowntimes: make([]SLIExcludedDowntime, len(v.excluded))}
	for i, d := range v.excluded {
		if d == nil || d.name == nil || !d.interval.valid() {
			return SLIValue{}, errors.New("invalid sli excluded downtime")
		}
		out.ExcludedDowntimes[i] = SLIExcludedDowntime{Name: *d.name, PeriodFrom: *d.interval.from, PeriodTo: *d.interval.to}
	}
	return out, nil
}

func (wire sliResponse) result(params SLAGetSLIParams) (*SLIResult, error) {
	const method = "sla.getsli"
	if wire.Periods == nil || wire.ServiceIDs == nil || wire.SLI == nil {
		return nil, requestError(method, ErrorKindProtocol, errors.New("sli result requires periods, serviceids, and sli arrays"))
	}
	rows := len(wire.Periods)
	if len(wire.ServiceIDs) == 0 {
		// No matching service means no rows, even with reporting periods.
		rows = 0
	}
	if len(wire.SLI) != rows || (len(wire.Periods) == 0 && len(wire.ServiceIDs) != 0) || params.Periods > 0 && len(wire.Periods) > params.Periods {
		return nil, requestError(method, ErrorKindProtocol, errors.New("sli dimensions do not match periods and services"))
	}
	out := &SLIResult{
		Periods:    make([]SLIPeriod, len(wire.Periods)),
		ServiceIDs: make([]ServiceID, len(wire.ServiceIDs)),
		SLI:        make([][]SLIValue, len(wire.SLI)),
	}
	if err := decodeSLIServiceIDs(out.ServiceIDs, wire.ServiceIDs, params.ServiceIDs); err != nil {
		return nil, resultError(method, err)
	}
	for i, period := range wire.Periods {
		if !period.valid() || i > 0 && *period.from < out.Periods[i-1].PeriodTo {
			return nil, requestError(method, ErrorKindProtocol, errors.New("invalid or overlapping sli periods"))
		}
		out.Periods[i] = SLIPeriod{PeriodFrom: *period.from, PeriodTo: *period.to}
	}
	for i, row := range wire.SLI {
		if len(row) != len(wire.ServiceIDs) {
			return nil, requestError(method, ErrorKindProtocol, errors.New("sli row does not match services"))
		}
		out.SLI[i] = make([]SLIValue, len(row))
		for j, cell := range row {
			value, err := cell.result()
			if err != nil {
				return nil, requestError(method, ErrorKindProtocol, err)
			}
			out.SLI[i][j] = value
		}
	}
	return out, nil
}

// The server can reorder the selected services or return a visible subset.
// Keep its column order and distinguish an empty scope from no filter.
func decodeSLIServiceIDs(target []ServiceID, messages []json.RawMessage, scope []ServiceID) error {
	allowed := make(map[string]bool, len(scope))
	for _, id := range scope {
		allowed[canonicalID(id)] = true
	}
	seen := make(map[string]bool, len(messages))
	for i, raw := range messages {
		id, err := decimalMutationID(raw)
		if err != nil {
			return err
		}
		key := canonicalID(id)
		if !positiveDecimalID(id) || seen[key] || scope != nil && !allowed[key] {
			return errResultIdentity
		}
		seen[key] = true
		target[i] = ServiceID(id)
	}
	return nil
}
