package zabbix

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
)

// MediaRecipients preserves Zabbix's scalar and array forms of sendto.
// Use Recipient for a scalar and RecipientList for email address lists.
type MediaRecipients struct {
	values []string
	single bool
}

// Recipient constructs a single scalar destination, including an explicit empty string.
func Recipient(address string) MediaRecipients {
	return MediaRecipients{values: []string{address}, single: true}
}

// RecipientList copies addresses. An empty non-nil list is sent as [].
// A nil slice produces an unset value, rejected by media writes.
func RecipientList(addresses []string) MediaRecipients {
	return MediaRecipients{values: slices.Clone(addresses)}
}

// Values returns a copy of the destinations in their original order.
func (r MediaRecipients) Values() []string { return slices.Clone(r.values) }

// IsList distinguishes a selected array (even of length one) from a scalar.
func (r MediaRecipients) IsList() bool { return !r.single && r.values != nil }

// MarshalJSON preserves the form chosen by the constructor or the server.
func (r MediaRecipients) MarshalJSON() ([]byte, error) {
	if r.single {
		return json.Marshal(r.values[0])
	}
	return json.Marshal(r.values)
}

// UnmarshalJSON rejects null destinations and replaces the receiver atomically.
func (r *MediaRecipients) UnmarshalJSON(data []byte) error {
	raw := bytes.TrimSpace(data)
	switch {
	case len(raw) > 0 && raw[0] == '"':
		var address string
		if err := json.Unmarshal(raw, &address); err != nil {
			return err
		}
		*r = Recipient(address)
	case len(raw) > 0 && raw[0] == '[':
		var addresses []*string
		if err := json.Unmarshal(raw, &addresses); err != nil {
			return err
		}
		values := make([]string, len(addresses))
		for i, address := range addresses {
			if address == nil {
				return errors.New("media address must be a string")
			}
			values[i] = *address
		}
		*r = MediaRecipients{values: values}
	default:
		return errors.New("media recipients must be a string or an array of strings")
	}
	return nil
}
