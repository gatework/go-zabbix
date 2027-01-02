package zabbix_test

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/gatework/go-zabbix"
)

func ExampleEventAPI_Get_problemWindow() {
	client, err := zabbix.New(os.Getenv("ZABBIX_URL"), zabbix.Version80, zabbix.WithAPIToken(os.Getenv("ZABBIX_API_TOKEN")))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Include problems that started before the incident window and were
	// still active at its start. Limit the query to the affected triggers.
	from := time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)
	till := from.Add(time.Hour - time.Second)
	const limit = 200
	problems, err := client.Event().Get(ctx, zabbix.EventGetParams{
		Source: new(zabbix.EventSourceTrigger), Object: new(0),
		ObjectIDs: []zabbix.EventObjectID{"12031", "12032"}, Value: []int{1},
		ProblemTimeFrom: new(from.Unix()), ProblemTimeTill: new(till.Unix()),
		Output: zabbix.Fields("eventid", "objectid", "clock", "r_eventid"), Limit: limit + 1,
	})
	if err != nil {
		panic(err)
	}
	if len(problems) > limit {
		fmt.Println("More than 200 matching problems. Narrow the trigger set.")
		return
	}
	for _, problem := range problems {
		fmt.Println(problem.ObjectID, problem.EventID, problem.Clock, problem.REventID)
	}
}
