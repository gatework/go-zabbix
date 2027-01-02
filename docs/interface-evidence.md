# Verify interface evidence

Start with a host the caller has selected. Its SNMP endpoint identifies a
connection to a device. The IF-MIB index identifies an interface on that
device. Keep the selected host ID, item ID and exact IF-MIB key together when
rechecking a port after rediscovery.

## Check the management address

`client.HostInterface().MatchSNMP(ctx, hostID, address)` takes a positive
decimal host ID and a `netip.Addr`. One `hostinterface.get` requests only SNMP
endpoints on that host. It reads the IDs, connection type, IP mode and address.
It never requests SNMP credentials or resolves DNS.

| Result | Meaning |
| --- | --- |
| Both slices empty | No SNMP endpoints are visible on this host |
| `len(Matching) == 0` and `len(Other) > 0` | No direct IP match |
| `len(Matching) == 1` | One endpoint uses the address. Check `Other` for additional endpoints |
| `len(Matching) > 1` | Several endpoints use this address |

The slices contain interface IDs. DNS endpoints always appear in `Other`,
even when their unused IP field matches. IPv4 and IPv4-mapped IPv6 addresses
compare equally. Scoped, unspecified and multicast addresses are rejected.
An invalid IP-mode row, conflicting owner, duplicate ID or more than 64
visible endpoints fails the lookup. The caller decides whether additional
endpoints are acceptable. A match says nothing about other hosts.

## Read a selected sample

After [selecting an item](monitoring.md#bind-the-physical-interface), save its
parsed key. Build the expectation from the saved binding before a later read.

```go
binding := zabbix.InterfaceBinding{
    HostID: "10084", ItemID: "42001",
    Key: zabbix.InterfaceItemKey{
        IfIndex: 7, Role: zabbix.InterfaceItemInbound, HighCapacity: true,
    },
}
sample, err := observation.InterfaceSample(binding)
if err != nil {
    return err
}
if sample.Status == "0" && sample.State == "0" && sample.RateBPS != nil {
    fmt.Println(sample.At, *sample.RateBPS)
}
```

`InterfaceSample` performs no I/O. It requires exactly one occurrence of the
selected item on the expected host and checks the ifIndex, direction,
counter width, storage type and units. Numeric `bps` and `Bps` samples yield
bits per second. A non-nil `RateBPS` can hold a measured zero. Status items
require unsigned values and empty units.

| `OperStatus` | IF-MIB value |
| --- | --- |
| 0 | No status sample |
| 1 | up |
| 2 | down |
| 3 | testing |
| 4 | unknown |
| 5 | dormant |
| 6 | notPresent |
| 7 | lowerLayerDown |

An absent or zero sample clock leaves `At` at its zero value, `RateBPS` nil
and `OperStatus` zero, even if the server supplies a placeholder value.
Otherwise `At` retains the UTC timestamp and nanoseconds. Disabled
(`Status == "1"`) or unsupported (`State == "1"`) items may still report
their last known value. The caller decides how recent a sample must be.

## Verify low-level discovery

`client.Metrics().DiscoverySource(ctx, hostID, itemID)` reads one item and
verifies its ownership chain. All requests use one credential generation.

| Result | Evidence | Requests |
| --- | --- | ---: |
| `!source.Discovered()` | Ordinary item, including a manually created item. Both discovery selections are explicitly empty and `flags` is `"0"` | 1 |
| `source.Discovered() && !source.Inherited()` | A discovered item with a matching host rule and prototype. Both report zero parent IDs | 2 |
| `source.Inherited()` | The rule and prototype each have a direct parent owned by the same linked template | 5 |

For a discovered item, `discoveryData.parent_itemid` identifies its prototype.
The SDK verifies the prototype's rule against the item's rule. The rule's
`templateid` identifies the **parent rule**. The SDK reads that rule with
`discoveryrule.get`, then verifies its prototype with `itemprototype.get`.
The parent rule's `hostid` identifies the owning template. A final
`template.get` selects that ID and the original host to obtain the template's
technical name in `TemplateHost`. Verification stops at this direct parent,
including when the linked template inherits from another template.

`DiscoveryStatus`, `RuleStatus` and `RuleState` preserve the reported item
discovery status, host rule status and host rule support state. Applications
own template allowlists and the decision to accept the evidence. Requests
are sequential. A missing object, incomplete selection, conflicting identity
or credential change discards the result. Check the error before interpreting
an empty field.
