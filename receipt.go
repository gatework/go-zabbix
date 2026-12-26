package zabbix

import "slices"

// IDReceipt records the IDs acknowledged by a mutation, in server order.
// An acknowledgement does not establish that the state has been read back.
// Its zero value represents no receipt.
type IDReceipt[I ~string] struct{ ids []string }

// IDs returns a copy. A successful empty removal or replacement yields an empty
// non-nil slice. The zero receipt yields nil.
func (r IDReceipt[I]) IDs() []I {
	if r.ids == nil {
		return nil
	}
	ids := make([]I, len(r.ids))
	for i, id := range r.ids {
		ids[i] = I(id)
	}
	return ids
}

// Len returns the number of affected IDs, including any permitted repetitions.
func (r IDReceipt[I]) Len() int { return len(r.ids) }

// SingleID returns the ID only if the receipt contains exactly one entry.
func (r IDReceipt[I]) SingleID() (I, bool) {
	if len(r.ids) != 1 {
		return "", false
	}
	return I(r.ids[0]), true
}

// FieldReceipt records the names acknowledged by a settings update.
type FieldReceipt struct{ fields []string }

// Fields returns a copy of the updated field names in server order.
func (r FieldReceipt) Fields() []string { return slices.Clone(r.fields) }

// Len returns the number of fields acknowledged by the server.
func (r FieldReceipt) Len() int { return len(r.fields) }
