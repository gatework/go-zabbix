package zabbix

import (
	"encoding/json"
	"slices"
)

// TaskRequest identifies one of the three operations supported by task.create.
// Use DiagnosticRequest, RefreshProxyRequest or CheckNowRequest.
type TaskRequest interface {
	taskRequest()
}

// DiagnosticRequest selects the sections to collect. An empty section object
// requests the server's default statistics for that section.
type DiagnosticRequest struct {
	HistoryCache  *DiagnosticSection `json:"historycache,omitempty"`
	ValueCache    *DiagnosticSection `json:"valuecache,omitempty"`
	Preprocessing *DiagnosticSection `json:"preprocessing,omitempty"`
	Alerting      *DiagnosticSection `json:"alerting,omitempty"`
	LLD           *DiagnosticSection `json:"lld,omitempty"`
}

func (DiagnosticRequest) taskRequest() {}

// DiagnosticSection requests specific statistics and top lists. Nil Stats
// selects the server default of "extend". Keys and limits depend on the section.
type DiagnosticSection struct {
	Stats []string         `json:"stats,omitzero"`
	Top   map[string]int32 `json:"top,omitzero"`
}

func (r DiagnosticRequest) validate() error {
	sections := []struct {
		section *DiagnosticSection
		stats   []string
		top     []string
	}{
		{r.HistoryCache, []string{"items", "values", "memory", "memory.data", "memory.index"}, []string{"values"}},
		{r.ValueCache, []string{"items", "values", "memory", "mode"}, []string{"values", "request.values"}},
		{r.Preprocessing, []string{"values", "preproc.values"}, []string{"values"}},
		{r.Alerting, []string{"alerts"}, []string{"media.alerts", "source.alerts"}},
		{r.LLD, []string{"rules", "values"}, []string{"values"}},
	}
	for _, s := range sections {
		if s.section == nil {
			continue
		}
		for _, name := range s.section.Stats {
			if !slices.Contains(s.stats, name) {
				return ValidationError("unsupported diagnostic statistic")
			}
		}
		for name := range s.section.Top {
			if !slices.Contains(s.top, name) {
				return ValidationError("unsupported diagnostic top list")
			}
		}
	}
	return nil
}

// RefreshProxyRequest requests configuration reloads for distinct proxies.
type RefreshProxyRequest struct {
	ProxyIDs []ProxyID `json:"proxyids"`
}

func (RefreshProxyRequest) taskRequest() {}

// CheckNowRequest executes an item or discovery rule immediately.
type CheckNowRequest struct {
	ItemID ItemID `json:"itemid"`
}

func (CheckNowRequest) taskRequest() {}

// TaskCreateParams derives the task type from Request. Only diagnostics may
// target a specific ProxyID. An omitted or zero ProxyID selects the server.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/task/create
type TaskCreateParams struct {
	Request TaskRequest `json:"request"`
	ProxyID *ProxyID    `json:"proxyid,omitempty"`
}

// MarshalJSON includes the matching Zabbix task discriminator.
func (p TaskCreateParams) MarshalJSON() ([]byte, error) {
	kind, err := p.taskType()
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		Type    int         `json:"type"`
		Request TaskRequest `json:"request"`
		ProxyID *ProxyID    `json:"proxyid,omitempty"`
	}{kind, p.Request, p.ProxyID})
}

func (p TaskCreateParams) validate() error {
	_, err := p.taskType()
	return err
}

// Match concrete types to reject both typed nils and unrelated types that
// embed the interface. No caller-provided discriminator can disagree with it.
func (p TaskCreateParams) taskType() (int, error) {
	switch r := p.Request.(type) {
	case *DiagnosticRequest:
		if r != nil {
			return p.diagnosticType(*r)
		}
	case DiagnosticRequest:
		return p.diagnosticType(r)
	case *RefreshProxyRequest:
		if r != nil {
			return p.refreshType(*r)
		}
	case RefreshProxyRequest:
		return p.refreshType(r)
	case *CheckNowRequest:
		if r != nil {
			return p.checkType(*r)
		}
	case CheckNowRequest:
		return p.checkType(r)
	}
	return 0, ValidationError("a supported non-nil task request is required")
}

func (p TaskCreateParams) diagnosticType(r DiagnosticRequest) (int, error) {
	if p.ProxyID != nil && *p.ProxyID != "0" {
		if err := requireWriteID(*p.ProxyID, "proxyid"); err != nil {
			return 0, err
		}
	}
	return 1, r.validate()
}

func (p TaskCreateParams) refreshType(r RefreshProxyRequest) (int, error) {
	if p.ProxyID != nil {
		return 0, ValidationError("proxyid is only valid for diagnostics")
	}
	if checkIDs(r.ProxyIDs) != nil || uniqueIDs(r.ProxyIDs) != nil {
		return 0, ValidationError("proxyids must contain distinct positive decimal ids")
	}
	return 2, nil
}

func (p TaskCreateParams) checkType(r CheckNowRequest) (int, error) {
	if p.ProxyID != nil {
		return 0, ValidationError("proxyid is only valid for diagnostics")
	}
	return 6, requireWriteID(r.ItemID, "itemid")
}
