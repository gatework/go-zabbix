//go:build integration

package zabbix

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// TestIntegrationCRUD validates create/delete id-result decoding (the `<x>ids`
// response keys) for a representative set of writable namespaces against a live
// Zabbix 7.4 server. Each sub-test creates a throwaway object, asserts the
// returned id is non-empty, and deletes it (with cleanup as a safety net).
func TestIntegrationCRUD(t *testing.T) {
	c, ctx := loginClient(t)

	// Register bounded cleanup before checking subsequent operations.
	deleted := make(map[string]bool)
	suffix := fmt.Sprintf("-%d", time.Now().UnixNano())

	t.Run("templategroup", func(t *testing.T) {
		ids, err := c.TemplateGroup().Create(ctx, TemplateGroupCreateParams{Name: "gozabbix-it-tg" + suffix})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.TemplateGroup().Delete, id)
		d, err := c.TemplateGroup().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("usergroup", func(t *testing.T) {
		ids, err := c.UserGroup().Create(ctx, UserGroupCreateParams{Name: "gozabbix-it-ug" + suffix})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.UserGroup().Delete, id)
		d, err := c.UserGroup().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("role", func(t *testing.T) {
		ids, err := c.Role().Create(ctx, RoleCreateParams{Name: "gozabbix-it-role" + suffix, Type: 1})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.Role().Delete, id)
		d, err := c.Role().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("regexp", func(t *testing.T) {
		ids, err := c.Regexp().Create(ctx, RegexpCreateParams{
			Name:       "gozabbix-it-re" + suffix,
			TestString: new("abc"),
			Expressions: []RegexpExpressionInput{
				// expression_type 0 (character string included) requires an empty delimiter.
				{Expression: "abc", ExpressionType: 0, CaseSensitive: new(0)},
			},
		})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.Regexp().Delete, id)
		d, err := c.Regexp().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("service", func(t *testing.T) {
		ids, err := c.Service().Create(ctx, ServiceCreateParams{Name: "gozabbix-it-svc" + suffix, Algorithm: 1, SortOrder: 0})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.Service().Delete, id)
		d, err := c.Service().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("connector", func(t *testing.T) {
		ids, err := c.Connector().Create(ctx, ConnectorCreateParams{Name: "gozabbix-it-conn" + suffix, URL: "https://example.invalid/collector"})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.Connector().Delete, id)
		d, err := c.Connector().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("proxy", func(t *testing.T) {
		ids, err := c.Proxy().Create(ctx, ProxyCreateParams{Name: "gozabbix-it-proxy" + suffix, OperatingMode: 0})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.Proxy().Delete, id)
		d, err := c.Proxy().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("valuemap", func(t *testing.T) {
		// Value maps belong to a disposable fixture host.
		hostID, _, _ := integrationHost(ctx, t, c)
		ids, err := c.ValueMap().Create(ctx, ValueMapCreateParams{
			HostID: hostID,
			Name:   "gozabbix-it-vm" + suffix,
			Mappings: []ValueMappingInput{
				{Type: new(0), Value: new("1"), NewValue: "up"},
			},
		})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.ValueMap().Delete, id)
		d, err := c.ValueMap().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("map", func(t *testing.T) {
		ids, err := c.Map().Create(ctx, MapCreateParams{Name: "gozabbix-it-map" + suffix, Width: 800, Height: 600})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.Map().Delete, id)
		d, err := c.Map().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("dashboard", func(t *testing.T) {
		ids, err := c.Dashboard().Create(ctx, DashboardCreateParams{
			Name:  "gozabbix-it-dash" + suffix,
			Pages: []DashboardPageInput{{}},
		})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.Dashboard().Delete, id)
		d, err := c.Dashboard().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("usermacro-global", func(t *testing.T) {
		ids, err := c.UserMacro().CreateGlobal(ctx, GlobalMacroCreateParams{Macro: fmt.Sprintf("{$GOZABBIX_IT_%d}", time.Now().UnixNano()), Value: "1"})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.UserMacro().DeleteGlobal, id)
		d, err := c.UserMacro().DeleteGlobal(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})

	t.Run("token", func(t *testing.T) {
		ids, err := c.APIToken().Create(ctx, TokenCreateParams{Name: "gozabbix-it-token" + suffix})
		id := checkCRUD(t, ids, err)
		cleanupCRUD(t, deleted, c.APIToken().Delete, id)
		d, err := c.APIToken().Delete(ctx, id)
		deletedCRUD(t, deleted, d, err, id)
	})
}

func cleanupCRUD[I ~string](t *testing.T, deleted map[string]bool, fn func(context.Context, ...I) (IDReceipt[I], error), id I) {
	t.Helper()
	t.Cleanup(func() {
		if deleted[t.Name()] {
			return
		}
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := fn(cleanup, id); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	})
}
func checkCRUD[I ~string](t *testing.T, ids IDReceipt[I], err error) I {
	t.Helper()
	if err != nil {
		integrationCheck(t, err)
	}
	id, ok := ids.SingleID()
	if !ok || id == "" {
		t.Fatalf("create returned ids %v, want exactly one non-empty id", ids)
	}
	return id
}
func deletedCRUD[I ~string](t *testing.T, deleted map[string]bool, delIDs IDReceipt[I], err error, id I) {
	t.Helper()
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if delIDs.Len() != 1 || delIDs.IDs()[0] != id {
		t.Fatalf("delete returned %v, want [%s]", delIDs, id)
	}
	deleted[t.Name()] = true
}
