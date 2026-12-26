//go:build integration

package zabbix

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestIntegrationAPM sends OTLP/HTTP into an isolated collector. Its only
// exporter speaks OTLP/gRPC to Zabbix Proxy, which writes to ClickHouse.
func TestIntegrationAPM(t *testing.T) {
	endpoint := os.Getenv("ZABBIX_OTLP")
	if endpoint == "" {
		t.Skip("requires make integration-apm")
	}
	if !regexp.MustCompile(`^http://127\.0\.0\.1:[0-9]+$`).MatchString(endpoint) || *zbxVersion != "8.0" {
		t.Fatal("invalid APM fixture")
	}
	c, ctx := loginClient(t)
	_, err := c.Settings().Update(ctx, SettingsUpdateParams{APMGlobalDB: &APMDatabaseInput{
		Status: new(1), URL: new("http://clickhouse:8123"), DB: new("zabbix"), AuthenticationType: new(0),
		Username: new("zabbix"), Password: new("fixture"), SSLVerifyPeer: new(0), SSLVerifyHost: new(0),
	}})
	integrationCheck(t, err)
	settings, err := c.Settings().Get(ctx)
	integrationCheck(t, err)
	if settings.APMGlobalDB == nil || settings.APMGlobalDB.DB != "zabbix" {
		t.Fatal("missing APM database")
	}
	ids, err := c.Proxy().Create(ctx, ProxyCreateParams{Name: "sdk-otel", OperatingMode: 0, APM: &ProxyAPMInput{DataCollectionStatus: new(1)}})
	id := integrationID(t, ids, err)
	proxies, err := c.Proxy().Get(ctx, ProxyGetParams{ProxyIDs: []ProxyID{id}, SelectAPM: Extend()})
	integrationCheck(t, err)
	if len(proxies) != 1 || proxies[0].APM.Value == nil || proxies[0].APM.Value.DataCollectionStatus != "1" {
		t.Fatal("missing APM proxy")
	}
	now := time.Now()
	traceID := TraceID(fmt.Sprintf("%032x", now.UnixNano()))
	sendTelemetry(t, ctx, endpoint, string(traceID), now)
	from, till := now.Unix()-30, now.Unix()+60
	deadline, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()
	for {
		logs, err := c.APMLog().Get(deadline, APMLogGetParams{TimeFrom: &from, TimeTill: &till, Limit: 2})
		integrationCheck(t, err)
		spans, err := c.APMSpan().Get(deadline, APMSpanGetParams{TimeFrom: &from, TimeTill: &till, Limit: 2})
		integrationCheck(t, err)
		traces, err := c.APMTrace().Get(deadline, APMTraceGetParams{TimeFrom: &from, TimeTill: &till, Limit: 2})
		integrationCheck(t, err)
		metrics, err := c.APMMetric().Get(deadline, APMMetricGetParams{TimeFrom: &from, TimeTill: &till, Types: []int{0}, Limit: 2})
		integrationCheck(t, err)
		if len(logs) == 1 && len(spans) == 1 && len(traces) == 1 && len(metrics) == 1 {
			for _, ts := range []json.Number{logs[0].Timestamp, spans[0].Timestamp, traces[0].Timestamp, metrics[0].TimeUnix} {
				ns, err := ts.Int64()
				integrationCheck(t, err)
				if ns > now.UnixNano() || now.UnixNano()-ns >= int64(time.Microsecond) {
					t.Fatal("unexpected telemetry timestamp")
				}
			}
			if logs[0].Body != "fixture" || logs[0].TraceID != traceID || spans[0].TraceID != traceID || spans[0].SpanID != logs[0].SpanID || traces[0].TraceID != traceID || traces[0].SpanCount.String() != "1" || metrics[0].MetricName != "sdk.gauge" || metrics[0].Value.String() != "42" || metrics[0].ServiceName != "sdk-otel" {
				t.Fatal("unexpected telemetry correlation or value")
			}
			count, err := c.APMTrace().Count(ctx, APMTraceCountParams{TimeFrom: &from, TimeTill: &till, TraceIDs: []TraceID{traceID}})
			integrationCheck(t, err)
			assertAPMProjections(t, ctx, c, &from, &till)
			if count != 1 {
				t.Fatalf("trace count %d", count)
			}
			return
		}
		select {
		case <-deadline.Done():
			t.Fatalf("telemetry missing: logs %d spans %d traces %d metrics %d", len(logs), len(spans), len(traces), len(metrics))
		case <-time.After(time.Second):
		}
	}
}

func sendTelemetry(t *testing.T, ctx context.Context, endpoint, traceID string, now time.Time) {
	t.Helper()
	const resource = `"resource":{"attributes":[{"key":"service.name","value":{"stringValue":"sdk-otel"}}]}`
	ids := `"traceId":"` + traceID + `","spanId":"0011223344556677"`
	ns := now.UnixNano()
	for signal, body := range map[string]string{
		"logs":    fmt.Sprintf(`{"resourceLogs":[{%s,"scopeLogs":[{"logRecords":[{%s,"timeUnixNano":"%d","body":{"stringValue":"fixture"},"severityText":"INFO"}]}]}]}`, resource, ids, ns),
		"traces":  fmt.Sprintf(`{"resourceSpans":[{%s,"scopeSpans":[{"spans":[{%s,"name":"sdk.operation","kind":2,"startTimeUnixNano":"%d","endTimeUnixNano":"%d"}]}]}]}`, resource, ids, ns, ns+1000000),
		"metrics": fmt.Sprintf(`{"resourceMetrics":[{%s,"scopeMetrics":[{"metrics":[{"name":"sdk.gauge","gauge":{"dataPoints":[{"timeUnixNano":"%d","asDouble":42}]}}]}]}]}`, resource, ns),
	} {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/v1/"+signal, strings.NewReader(body))
		integrationCheck(t, err)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		integrationCheck(t, err)
		integrationCheck(t, resp.Body.Close())
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: HTTP %d", signal, resp.StatusCode)
		}
	}
}

func assertAPMProjections(t *testing.T, ctx context.Context, c *Client, from, till *int64) {
	t.Helper()
	empty := []string{}
	logs, err := c.APMLog().Get(ctx, APMLogGetParams{TimeFrom: from, TimeTill: till, Output: Fields(empty...)})
	integrationCheck(t, err)
	spans, err := c.APMSpan().Get(ctx, APMSpanGetParams{TimeFrom: from, TimeTill: till, Output: Fields(empty...)})
	integrationCheck(t, err)
	traces, err := c.APMTrace().Get(ctx, APMTraceGetParams{TimeFrom: from, TimeTill: till, Output: Fields(empty...)})
	integrationCheck(t, err)
	metrics, err := c.APMMetric().Get(ctx, APMMetricGetParams{TimeFrom: from, TimeTill: till, Types: []int{0}, Output: Fields(empty...)})
	integrationCheck(t, err)
	if len(logs) != 1 || len(spans) != 1 || len(traces) != 1 || len(metrics) != 1 || logs[0].TraceID != "" || spans[0].SpanID != "" || traces[0].TraceID != "" || metrics[0].MetricName != "" {
		t.Fatal("empty projection lost row counts or disclosed unselected fields")
	}
	logCount, err := c.APMLog().Count(ctx, APMLogCountParams{TimeFrom: from, TimeTill: till})
	integrationCheck(t, err)
	spanCount, err := c.APMSpan().Count(ctx, APMSpanCountParams{TimeFrom: from, TimeTill: till})
	integrationCheck(t, err)
	metricCount, err := c.APMMetric().Count(ctx, APMMetricCountParams{TimeFrom: from, TimeTill: till, Types: []int{0}})
	integrationCheck(t, err)
	if logCount != 1 || spanCount != 1 || metricCount != 1 {
		t.Fatal("unexpected telemetry counts")
	}
}
