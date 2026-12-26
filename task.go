package zabbix

import (
	"context"
	"encoding/json"
)

// TaskAPI wraps the "task" API namespace.
type TaskAPI struct{ client *Client }

// Task returns the task service.
func (c *Client) Task() TaskAPI { return TaskAPI{c} }

// Task object.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/task/object
type Task struct {
	Request json.RawMessage `json:"request,omitempty"`
	TaskID  TaskID          `json:"taskid,omitempty"`
	Type    string          `json:"type,omitempty"`
	Status  string          `json:"status,omitempty"`
	Clock   string          `json:"clock,omitempty"`
	TTL     string          `json:"ttl,omitempty"`
	ProxyID ProxyID         `json:"proxyid,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
}

// TaskGetParams are the parameters for task.get. Unlike most get methods, task.get
// does NOT accept the common query options (limit, sort, filter, search), so it
// exposes only its supported parameters.
// TaskGetParams queries the list form of task.get.
// Use Fields or Extend for projections. RelationSelection also supports Count.
type TaskGetParams struct {
	Output  Selection `json:"output,omitzero"`
	TaskIDs []TaskID  `json:"taskids,omitzero"`
}

// Create creates tasks and returns the new task ids.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/task/create
func (s TaskAPI) Create(ctx context.Context, tasks ...TaskCreateParams) (IDReceipt[TaskID], error) {
	return mutateIDs[TaskID](ctx, s.client, "task.create", "taskids", tasks)
}

// Get retrieves tasks matching params.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/task/get
func (s TaskAPI) Get(ctx context.Context, params TaskGetParams) ([]Task, error) {
	return getList[Task](ctx, s.client, "task.get", params)
}

// GetMap retrieves objects keyed by their server IDs. Empty results are a non-nil map.
func (s TaskAPI) GetMap(ctx context.Context, params TaskGetParams) (map[TaskID]Task, error) {
	return getMap[TaskID, Task](ctx, s.client, "task.get", "taskid", params)
}
