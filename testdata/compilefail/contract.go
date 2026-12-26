// Package compilefail deliberately misuses the SDK. Each marked line must
// fail independently when compiled by TestPublicTypeBoundaries.
package compilefail

import "github.com/gatework/go-zabbix"

var (
	_                                  = zabbix.HostGetParams{HostIDs: []zabbix.ItemID{"1"}}                                                   // reject
	_                                  = zabbix.ItemUpdateParams{ItemID: zabbix.HostID("1")}                                                   // reject
	_                                  = zabbix.HostGetParams{Output: zabbix.Count()}                                                          // reject
	_                                  = zabbix.HostGetParams{SelectTags: zabbix.Count()}                                                      // reject
	_                                  = zabbix.HostGetParams{SelectItems: "count"}                                                            // reject
	_                                  = zabbix.Filter{"name": map[string]int{}}                                                               // reject
	_                                  = zabbix.Search{"name": zabbix.Scalar(1)}                                                               // reject
	_ zabbix.IDReceipt[zabbix.EventID] = zabbix.IDReceipt[zabbix.TaskID]{}                                                                     // reject
	_                                  = zabbix.UserGroupUpdateParams{HostGroupRights: []zabbix.UserGroupRightInput[zabbix.TemplateGroupID]{}} // reject
)
