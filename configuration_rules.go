package zabbix

import "errors"

// ConfigurationExportOptions selects the object IDs in a configuration export.
// Each nil slice omits the category and a non-nil empty slice sends [].
type ConfigurationExportOptions struct {
	GlobalRegexes []RegexpID `json:"global_regexes,omitzero"`

	Hosts          []HostID          `json:"hosts,omitzero"`
	Images         []ImageID         `json:"images,omitzero"`
	Maps           []MapID           `json:"maps,omitzero"`
	MediaTypes     []MediaTypeID     `json:"mediaTypes,omitzero"`
	TemplateGroups []TemplateGroupID `json:"template_groups,omitzero"`
	HostGroups     []HostGroupID     `json:"host_groups,omitzero"`
	Templates      []TemplateID      `json:"templates,omitzero"`
}

func (o ConfigurationExportOptions) validate() error {
	return errors.Join(checkLinkIDs(o.GlobalRegexes), checkLinkIDs(o.Hosts), checkLinkIDs(o.Maps), checkLinkIDs(o.Templates), checkLinkIDs(o.TemplateGroups), checkLinkIDs(o.HostGroups), checkLinkIDs(o.Images), checkLinkIDs(o.MediaTypes))
}

// ImportRule configures object types that support creation and modification.
type ImportRule struct {
	CreateMissing  *bool `json:"createMissing,omitempty"`
	UpdateExisting *bool `json:"updateExisting,omitempty"`
}

// ImportSyncRule can also remove entities absent from the import source.
type ImportSyncRule struct {
	CreateMissing  *bool `json:"createMissing,omitempty"`
	UpdateExisting *bool `json:"updateExisting,omitempty"`
	DeleteMissing  *bool `json:"deleteMissing,omitempty"`
}

// ImportLinkRule controls which template links to add or remove.
type ImportLinkRule struct {
	CreateMissing *bool `json:"createMissing,omitempty"`
	DeleteMissing *bool `json:"deleteMissing,omitempty"`
}

// ConfigurationImportRules restricts each category to its supported actions.
// The zero value sends an empty rules object. Zabbix defaults each flag to false.
type ConfigurationImportRules struct {
	GlobalRegexes *ImportRule `json:"global_regexes,omitempty"`
	Dashboards    *ImportRule `json:"dashboards,omitempty"`

	DiscoveryRules     *ImportSyncRule `json:"discoveryRules,omitempty"`
	Graphs             *ImportSyncRule `json:"graphs,omitempty"`
	HostGroups         *ImportRule     `json:"host_groups,omitempty"`
	TemplateGroups     *ImportRule     `json:"template_groups,omitempty"`
	Hosts              *ImportRule     `json:"hosts,omitempty"`
	HTTPTests          *ImportSyncRule `json:"httptests,omitempty"`
	Images             *ImportRule     `json:"images,omitempty"`
	Items              *ImportSyncRule `json:"items,omitempty"`
	Maps               *ImportRule     `json:"maps,omitempty"`
	MediaTypes         *ImportRule     `json:"mediaTypes,omitempty"`
	TemplateLinkage    *ImportLinkRule `json:"templateLinkage,omitempty"`
	Templates          *ImportRule     `json:"templates,omitempty"`
	TemplateDashboards *ImportSyncRule `json:"templateDashboards,omitempty"`
	Triggers           *ImportSyncRule `json:"triggers,omitempty"`
	ValueMaps          *ImportSyncRule `json:"valueMaps,omitempty"`
}
