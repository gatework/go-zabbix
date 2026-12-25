package zabbix

// ConfigurationExportOptions selects the object IDs in a configuration export.
// Each nil slice omits the category and a non-nil empty slice sends [].
type ConfigurationExportOptions struct {
	GlobalRegexes []string `json:"global_regexes,omitzero"`

	Hosts          []string `json:"hosts,omitzero"`
	Images         []string `json:"images,omitzero"`
	Maps           []string `json:"maps,omitzero"`
	MediaTypes     []string `json:"mediaTypes,omitzero"`
	TemplateGroups []string `json:"template_groups,omitzero"`
	HostGroups     []string `json:"host_groups,omitzero"`
	Templates      []string `json:"templates,omitzero"`
}

func (o ConfigurationExportOptions) validate() error {
	for _, ids := range [][]string{o.GlobalRegexes, o.Hosts, o.Images, o.Maps, o.MediaTypes, o.TemplateGroups, o.HostGroups, o.Templates} {
		for _, id := range ids {
			if !positiveDecimalID(id) {
				return ValidationError("export options require positive decimal ids")
			}
		}
	}
	return nil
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
