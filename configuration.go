package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// ConfigurationAPI wraps the "configuration" API namespace.
type ConfigurationAPI struct{ client *Client }

// Configuration returns the configuration service.
func (c *Client) Configuration() ConfigurationAPI { return ConfigurationAPI{c} }

// ConfigurationExportParams are the parameters for configuration.export.
type ConfigurationExportParams struct {
	Format      string                     `json:"format"`
	Prettyprint bool                       `json:"prettyprint,omitempty"`
	Options     ConfigurationExportOptions `json:"options"`
}

// ConfigurationImportParams are the parameters for configuration.import and
// configuration.importcompare.
type ConfigurationImportParams struct {
	Format string                   `json:"format"`
	Source string                   `json:"source"`
	Rules  ConfigurationImportRules `json:"rules"`
}

// Export returns serialized configuration in json, xml, or yaml format.
// Use ExportRaw to receive the dynamic configuration object in raw format.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/configuration/export
func (s ConfigurationAPI) Export(ctx context.Context, params ConfigurationExportParams) (string, error) {
	switch params.Format {
	case "json", "xml", "yaml":
	default:
		return "", requestError("configuration.export", ErrorKindInvalidParams, errors.New("format must be json, xml, or yaml; use exportraw for raw"))
	}
	if err := params.Options.validate(); err != nil {
		return "", requestError("configuration.export", ErrorKindInvalidParams, err)
	}
	var out string
	err := s.client.call(ctx, "configuration.export", params, &out)
	return out, err
}

// ExportRaw returns the dynamic configuration object as JSON without decoding its
// format-dependent fields. options has the same shape as Export's Options field.
// Zabbix 7.4 CConfiguration::validateExport accepts raw, and CRawExportWriter::write
// returns the configuration object rather than a serialized string.
func (s ConfigurationAPI) ExportRaw(ctx context.Context, options ConfigurationExportOptions) (json.RawMessage, error) {
	if err := options.validate(); err != nil {
		return nil, requestError("configuration.export", ErrorKindInvalidParams, err)
	}
	params := ConfigurationExportParams{Format: "raw", Options: options}
	var raw json.RawMessage
	if err := s.client.call(ctx, "configuration.export", params, &raw); err != nil {
		return nil, err
	}
	if result := bytes.TrimSpace(raw); len(result) == 0 || result[0] != '{' {
		return nil, requestError("configuration.export", ErrorKindProtocol, errors.New("raw export result must be an object"))
	}
	return raw, nil
}

func (p ConfigurationImportParams) validate() error {
	switch p.Format {
	case "json", "xml", "yaml":
	default:
		return ValidationError("import format must be json, xml or yaml")
	}
	if p.Source == "" {
		return ValidationError("import source is required")
	}
	return nil
}

// Import applies configuration according to the specified rules. Only a true
// server result indicates success.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/configuration/import
func (s ConfigurationAPI) Import(ctx context.Context, params ConfigurationImportParams) error {
	const method = "configuration.import"
	if err := params.validate(); err != nil {
		return requestError(method, ErrorKindInvalidParams, err)
	}
	return requireSuccess(ctx, s.client, method, params)
}

// ImportCompare returns the format-dependent differences as lossless JSON.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/configuration/importcompare
func (s ConfigurationAPI) ImportCompare(ctx context.Context, params ConfigurationImportParams) (json.RawMessage, error) {
	const method = "configuration.importcompare"
	if err := params.validate(); err != nil {
		return nil, requestError(method, ErrorKindInvalidParams, err)
	}
	var out json.RawMessage
	if err := s.client.call(ctx, method, params, &out); err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(out, []byte("{")) && !isEmptyArray(out) {
		return nil, requestError(method, ErrorKindProtocol, errors.New("expected configuration differences or an empty array"))
	}
	return out, nil
}

// ImportReport is returned when Zabbix 8.0 collects missing references.
// MissingObjects and Changes retain the format-specific object structure.
type ImportReport struct {
	MissingObjects json.RawMessage            `json:"missingObjects"`
	Changes        map[string]json.RawMessage `json:"-"`
}

// ImportWithReport applies the import once, requesting missing references.
func (s ConfigurationAPI) ImportWithReport(ctx context.Context, p ConfigurationImportParams) (*ImportReport, error) {
	return s.importReport(ctx, "configuration.import", p)
}

// ImportCompareWithReport previews changes and includes missing references.
func (s ConfigurationAPI) ImportCompareWithReport(ctx context.Context, p ConfigurationImportParams) (*ImportReport, error) {
	return s.importReport(ctx, "configuration.importcompare", p)
}

func (s ConfigurationAPI) importReport(ctx context.Context, method string, p ConfigurationImportParams) (*ImportReport, error) {
	if err := p.validate(); err != nil {
		return nil, requestError(method, ErrorKindInvalidParams, err)
	}
	args := struct {
		ConfigurationImportParams
		ReturnMissingObjects bool `json:"returnMissingObjects"`
	}{p, true}
	var raw json.RawMessage
	if err := s.client.call(ctx, method, args, &raw); err != nil {
		return nil, err
	}
	// Preserve extension fields but never let a later entry hide an earlier
	// reference failure or proposed change.
	fields := make(map[string]json.RawMessage)
	err := readKeyedResult(raw, false, func(name string, value json.RawMessage) error {
		if name != "missingObjects" && strings.EqualFold(name, "missingObjects") {
			return errAmbiguousField
		}
		fields[name] = value
		return nil
	})
	if err != nil {
		return nil, resultError(method, err)
	}
	missing := bytes.TrimSpace(fields["missingObjects"])
	if len(missing) == 0 || (missing[0] != '{' && missing[0] != '[') {
		return nil, requestError(method, ErrorKindProtocol, errors.New("missing reference report"))
	}
	delete(fields, "missingObjects")
	return &ImportReport{MissingObjects: missing, Changes: fields}, nil
}
