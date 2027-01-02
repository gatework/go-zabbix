package zabbix

import (
	"math"
	"testing"
)

func TestEventProblemWindowRejectedBeforeRequest(t *testing.T) {
	t.Parallel()
	zero, one := new(int64(0)), new(int64(1))
	for _, tc := range []struct {
		name       string
		from, till *int64
		source     *EventSource
		object     *int
	}{
		{"from only", zero, nil, nil, nil},
		{"till only", nil, zero, nil, nil},
		{"negative", new(int64(-1)), one, nil, nil},
		{"reversed", one, zero, nil, nil},
		{"past timestamp limit", zero, new(int64(math.MaxInt32 + 1)), nil, nil},
		{"discovery", zero, one, new(EventSourceDiscovery), new(1)},
		{"internal trigger", zero, one, new(EventSourceInternal), new(0)},
		{"trigger service", zero, one, nil, new(6)},
		{"service trigger", zero, one, new(EventSourceService), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return []Event{}, nil })
			q := EventGetParams{ProblemTimeFrom: tc.from, ProblemTimeTill: tc.till, Source: tc.source, Object: tc.object}
			count := EventCountParams{ProblemTimeFrom: tc.from, ProblemTimeTill: tc.till, Source: tc.source, Object: tc.object}
			ctx := t.Context()
			_, getErr := c.Event().Get(ctx, q)
			_, mapErr := c.Event().GetMap(ctx, q)
			_, countErr := c.Event().Count(ctx, count)
			_, groupErr := c.Event().GroupByObject(ctx, count)
			_, groupedCountErr := c.Event().CountByObject(ctx, count)
			if len(*requests) != 0 {
				t.Errorf("invalid problem window sent %d requests", len(*requests))
			}
			for _, err := range []error{getErr, mapErr, countErr, groupErr, groupedCountErr} {
				assertQueryError(t, err, "event.get", ErrorKindInvalidParams)
			}
		})
	}
}

func TestEventProblemWindowWire(t *testing.T) {
	t.Parallel()
	zero := new(int64(0))
	for _, tc := range []struct {
		name string
		q    EventGetParams
		want string
	}{
		{"epoch", EventGetParams{ProblemTimeFrom: zero, ProblemTimeTill: zero},
			`{"problem_time_from":0,"problem_time_till":0}`},
		{"trigger", EventGetParams{Source: new(EventSourceTrigger), Object: new(0),
			ProblemTimeFrom: zero, ProblemTimeTill: new(int64(math.MaxInt32)), Value: []int{1}},
			`{"source":0,"object":0,"problem_time_from":0,"problem_time_till":2147483647,"value":[1]}`},
		{"service", EventGetParams{Source: new(EventSourceService), Object: new(6),
			ProblemTimeFrom: zero, ProblemTimeTill: new(int64(1))},
			`{"source":4,"object":6,"problem_time_from":0,"problem_time_till":1}`},
		{"one event bound", EventGetParams{TimeFrom: zero, Source: new(EventSourceInternal), Object: new(0)},
			`{"time_from":0,"source":3,"object":0}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := queryFixtureClient(t, "event.get", tc.want, `[]`)
			if _, err := c.Event().Get(t.Context(), tc.q); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestEventAcknowledgeRejectsSelfCauseBeforeRequest(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		ids   []EventID
		cause EventID
	}{
		{"same event", []EventID{"42"}, "42"},
		{"alias in batch", []EventID{"7", "0042"}, "42"},
		{"alias cause", []EventID{"42"}, "00042"},
		{"large ID", []EventID{"9007199254740993"}, "09007199254740993"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, requests := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
			_, err := c.Event().Acknowledge(t.Context(), EventAcknowledgeParams{
				EventIDs: tc.ids, CauseEventID: &tc.cause, Message: new("explain rank change"),
			})
			if len(*requests) != 0 {
				t.Errorf("self cause sent %d requests", len(*requests))
			}
			assertQueryError(t, err, "event.acknowledge", ErrorKindInvalidParams)
		})
	}
}
