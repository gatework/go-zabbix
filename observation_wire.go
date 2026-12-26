package zabbix

import "encoding/json"

func metricHostOutput() Selection {
	return Fields("hostid", "name", "host", "status", "maintenance_status", "maintenance_type")
}

func decodeObservedHost(raw []byte, h *Host) error {
	return decodeProtocolObject(raw, map[string]any{
		"hostid": &h.HostID, "name": &h.Name, "host": &h.Host, "status": &h.Status,
		"maintenance_status": &h.MaintenanceStatus, "maintenance_type": &h.MaintenanceType,
	})
}

func decodeObservedItem(raw []byte, item *Item) error {
	var discovery, rule, tags json.RawMessage
	if err := decodeProtocolObject(raw, map[string]any{
		"itemid": &item.ItemID, "hostid": &item.HostID, "key_": &item.Key, "name": &item.Name,
		"status": &item.Status, "state": &item.State, "type": &item.Type, "value_type": &item.ValueType,
		"units": &item.Units, "snmp_oid": &item.SNMPOID, "master_itemid": &item.MasterItemID, "flags": &item.Flags,
		"lastclock": &item.LastClock, "lastns": &item.LastNS, "lastvalue": &item.LastValue,
		"discoveryData": &discovery, "discoveryRule": &rule, "tags": &tags,
	}); err != nil {
		return err
	}
	if tags != nil {
		rows, err := decodeObjectRows(tags, func(raw []byte, tag *Tag) error {
			return decodeProtocolObject(raw, map[string]any{"tag": &tag.Tag, "value": &tag.Value})
		})
		if err != nil {
			return err
		}
		item.Tags = rows
	}
	item.DiscoveryData.Present = discovery != nil
	if discovery != nil && !isEmptyArray(discovery) {
		d := new(DiscoveryData)
		if err := decodeProtocolObject(discovery, map[string]any{
			"parent_itemid": &d.ParentItemID, "key_": &d.Key, "status": &d.Status,
		}); err != nil {
			return err
		}
		item.DiscoveryData.Value = d
	}
	item.DiscoveryRule.Present = rule != nil
	if rule != nil && !isEmptyArray(rule) {
		r := new(DiscoveryRule)
		if err := decodeProtocolObject(rule, map[string]any{
			"itemid": &r.ItemID, "hostid": &r.HostID, "templateid": &r.TemplateID, "key_": &r.Key, "status": &r.Status, "state": &r.State,
		}); err != nil {
			return err
		}
		item.DiscoveryRule.Value = r
	}
	return nil
}
