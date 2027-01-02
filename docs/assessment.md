# Assess monitoring coverage and incidents

Use the same [observation](monitoring.md) for both reports. The methods
perform no I/O and read no system clock. Choose a freshness limit for the
items you selected. Pass an explicit reference time after the read.

```go
obs, err := client.Metrics().Observe(ctx, query)
if err != nil {
    return err
}
coverage, err := obs.AssessCoverage(time.Now(), 5*time.Minute)
if err != nil {
    return err
}
alerts, err := obs.Incidents()
if err != nil {
    return err
}
for _, item := range coverage.Items {
    fmt.Println(item.ItemID, item.Status, item.State, item.SampleQuality,
        item.InternalCoverage, item.ActiveInternalTriggerIDs)
}
scope := make(map[zabbix.TriggerID]zabbix.TriggerCoverage, len(coverage.Triggers))
for _, trigger := range coverage.Triggers {
    scope[trigger.TriggerID] = trigger
}
for _, incident := range alerts.Incidents {
    trigger := scope[incident.TriggerID]
    fmt.Println(incident.EventID, incident.State, trigger.Selected,
        trigger.OtherItems, trigger.CrossHostItems)
}
```

## What covers the selected items?

`coverage.Host` contains only the host ID, monitoring status and maintenance
flags. `Host.Collecting()` requires monitoring to be enabled and maintenance
to permit collection. An item can retain a recent sample while disabled
(`Status == "1"`) or unsupported (`State == "1"`). Empty flags remain unknown.

`SampleAt` uses [the latest item timestamp](interface-evidence.md) in UTC.
`SampleCurrent` includes both endpoints of the interval from `asOf - maxAge`
through `asOf`. Earlier samples are `SampleStale`, later samples are
`SampleFuture`, and missing or zero clocks yield `SampleMissing` with a zero
`SampleAt`. `NSKnown` is true only when a sample includes nanoseconds.
A zero reference time or nonpositive age returns
`MetricErrorInvalidQuery`. Sample quality describes time alone. Use
`InterfaceSample` to check a port binding and read its actual value.

Every visible referencing trigger appears in the item's `TriggerIDs`.
`TriggerCoverage.Selected` lists selected item IDs in dependency order.
`OtherItems` counts dependencies elsewhere on the same host.
`CrossHostItems` counts dependencies on other hosts. An incident on a
trigger spanning several items cannot establish which one caused it.

`ActiveInternal()` requires an enabled trigger with a normal expression state
and all visible dependencies inside the selection. Both OK and PROBLEM
values qualify. A trigger referencing two selected items counts for both,
even if one item is disabled. Check host and item flags independently.

| Item's `InternalCoverage` | Evidence |
| --- | --- |
| `CoverageSeen` | At least one matching trigger, listed in `ActiveInternalTriggerIDs` |
| `CoverageNotSeen` | No match among the visible triggers and no known trigger truncation |
| `CoverageUnknown` | No visible match and the trigger scope may be incomplete |

Truncating problems or events alone leaves trigger coverage unchanged.
Always inspect `Partial` and `Coverage`. A truncated trigger list also
limits both alert lookups. API permissions can hide rows even when all
truncation flags are false.

## What happened to a problem?

`Incidents` joins by the problem event ID. Rows from `problem.get` come first,
followed by additional problem events from `event.get`, in each response's
order. A problem can predate the event window or recover between the reads.

| State | Evidence |
| --- | --- |
| `IncidentOpenAtRead` | Visible as unresolved at the first read, no recovery reference in the second |
| `IncidentRecovered` | Explicit recovery ID and a matching visible OK event |
| `IncidentRecoveryReferenced` | Explicit recovery ID, OK details unavailable, possibly outside the event window |
| `IncidentUnknown` | Only a problem event, with no explicit recovery ID |

`Problem`, `Event` and `Recovery` preserve separate reads, including changes
in severity, acknowledgement and suppression. Missing reads are nil.
`At` is the UTC event occurrence time. `NSKnown` distinguishes reported
nanoseconds, including zero, from omitted precision. A conflict between
two reported nanosecond values invalidates the result. If only one read
has that precision, recovery ordering uses the known value.

Multiple problems on one trigger may share a recovery. The report keeps
each recovery independent. OK events with no visible reference stay in
`UnpairedOK` in response order. A nearby OK on the same trigger cannot
establish a pairing. These reads do not establish current health.

## Replaying a saved observation

Both methods check the retained evidence before returning any results.
They reject conflicting identities, out-of-scope triggers, malformed flags
and timestamps, invalid recovery links or oversized lists with
`MetricErrorInvalidData`. The original event window and omitted rows cannot
be reconstructed from an observation. Preserve the query and truncation
metadata alongside it. A lone `Partial` flag with no detail makes missing
trigger coverage unknown.

See the runnable [coverage](../observation_assessment_test.go) and
[incident](../observation_incidents_test.go) examples.
