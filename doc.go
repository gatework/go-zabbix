// Package zabbix provides typed Zabbix 7.4 and 8.0 JSON-RPC operations and bounded
// device and traffic monitoring queries. Select the target API with [New] or
// discover it with [Dial]. API calls use bearer authentication
// with API tokens or login sessions. WebClient separately obtains chart PNGs
// using a genuine signed web-session cookie.
//
// Original client author: Resul Çelik, 2024.
package zabbix
