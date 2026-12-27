package zabbix

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
)

// RequestStage identifies how far a single RPC progressed. It does not
// identify the stage of an enclosing workflow such as ReplaceVerified.
type RequestStage string

const (
	// RequestStagePreflight means the SDK did not invoke the HTTP client.
	RequestStagePreflight RequestStage = "preflight"
	// RequestStageDispatch means HTTP Do failed. Delivery is unknown.
	RequestStageDispatch RequestStage = "dispatch"
	// RequestStageResponse includes HTTP status, body, JSON-RPC and receipt checks.
	RequestStageResponse RequestStage = "response"
)

// ErrWriteUnconfirmed matches a typed mutation that entered HTTP dispatch
// without a reliable acknowledgement or JSON-RPC rejection. Reconcile state
// before deciding whether another write is appropriate. Raw Call, session
// management and readback requests do not infer the outcome of any write.
var ErrWriteUnconfirmed = errors.New("zabbix: write outcome unconfirmed")

// Is reports whether the caller needs to reconcile a typed mutation.
func (e *RequestError) Is(target error) bool {
	return target == ErrWriteUnconfirmed && e.WriteUnconfirmed
}

// Only classify operations present in the versioned contract. The matrix
// test independently checks reads, previews and session operations.
func typedMutation(method string) bool {
	if _, ok := methodVersions[method]; !ok {
		return false
	}
	_, action, _ := strings.Cut(method, ".")
	switch action {
	case "create", "delete", "update", "massadd", "massremove", "massupdate",
		"createglobal", "deleteglobal", "updateglobal", "replacehostinterfaces",
		"acknowledge", "clear", "execute", "generate", "import", "offboard", "propagate",
		"provision", "push", "resettimewindows", "resettotp", "unblock":
		return true
	}
	return false
}

// An extension name passed to Call is arbitrary caller text.
func methodLabel(method string) string {
	if _, known := methodVersions[method]; known || method == "web.chart" || method == "web.login" {
		return method
	}
	return "raw"
}

// This event records the JSON-RPC exchange. Namespace receipt validation
// and readback may still fail after a well-formed result has been received.
func (c *Client) logExchange(ctx context.Context, method string, id int64, started time.Time, status int, err error) {
	stage, kind := RequestStageResponse, ErrorKindUnknown
	if req, ok := errors.AsType[*RequestError](err); ok {
		stage, kind = req.Stage, req.Kind
	}
	c.logger.LogAttrs(ctx, slog.LevelDebug, "zabbix rpc completed",
		slog.String("component", "go-zabbix"), slog.String("method", methodLabel(method)),
		slog.Int64("id", id), slog.Int64("duration_ms", time.Since(started).Milliseconds()),
		slog.Int("http_status", status), slog.String("stage", string(stage)), slog.String("error_kind", string(kind)))
}
