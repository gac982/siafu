// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package httpx

import (
	"context"
	"reflect"
	"testing"

	"github.com/gac982/siafu/internal/config"
	"github.com/gac982/siafu/internal/vars"
)

func TestPreparedStepMetadata(t *testing.T) {
	cfg := &config.Config{
		Target: config.Target{
			BaseURL: "http://127.0.0.1:1",
			Headers: map[string]string{"X-Target": "t-${ENV:TARGET_TOKEN}"},
		},
		Vars: map[string]string{"global": "${ENV:GLOBAL_TOKEN}"},
		Scenarios: []config.Scenario{{Name: "s", Steps: []config.Step{
			{
				Name: "http",
				Request: config.Request{
					Method:  "GET",
					URL:     "/x/${ENV:HTTP_ID}",
					Body:    "${ENV:HTTP_BODY}",
					Headers: map[string]string{"X-Step": "${ENV:HTTP_HEADER}"},
				},
				Extract: map[string]string{"id": "json:id"},
			},
			{
				Name: "ws",
				WebSocket: &config.WebSocketStep{
					Action:     config.WSActionConnect,
					Connection: "c",
					URL:        "ws://127.0.0.1:1/${ENV:WS_ID}",
					Text:       "${ENV:WS_TEXT}",
					Headers:    map[string]string{"X-WS": "${ENV:WS_HEADER}"},
				},
			},
		}}},
	}
	plan, err := Prepare(cfg)
	if err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}

	httpStep := plan.Scenarios[0].Steps[0]
	if got := httpStep.Protocol(); got != "http" {
		t.Errorf("HTTP step protocol = %q; want http", got)
	}
	assertEnvRefs(t, "HTTP step", httpStep.EnvRefs(), []string{"HTTP_BODY", "HTTP_HEADER", "HTTP_ID", "TARGET_TOKEN"})
	if !httpStep.Extracts() {
		t.Error("HTTP step with extract rules reports Extracts() = false")
	}

	wsPrepared := plan.Scenarios[0].Steps[1]
	if got := wsPrepared.Protocol(); got != "websocket" {
		t.Errorf("WS step protocol = %q; want websocket", got)
	}
	assertEnvRefs(t, "WS step", wsPrepared.EnvRefs(), []string{"TARGET_TOKEN", "WS_HEADER", "WS_ID", "WS_TEXT"})
	if wsPrepared.Extracts() {
		t.Error("WebSocket step reports Extracts() = true")
	}

	assertEnvRefs(t, "plan", plan.EnvRefs(), []string{
		"GLOBAL_TOKEN", "HTTP_BODY", "HTTP_HEADER", "HTTP_ID", "TARGET_TOKEN",
		"WS_HEADER", "WS_ID", "WS_TEXT",
	})
	if got, want := plan.EnvRefs(), cfg.EnvRefs(); !reflect.DeepEqual(got, want) {
		t.Errorf("plan.EnvRefs() = %v; cfg.EnvRefs() = %v", got, want)
	}
}

func assertEnvRefs(t *testing.T, label string, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s EnvRefs() = %v; want %v", label, got, want)
	}
}

func TestSessionResetIterationClosesWebSockets(t *testing.T) {
	srv, _ := echoWebSocketServer(t, nil)
	target := targetFor(srv.URL)
	client := clientFor(t, target)

	connect := prepareOne(t, target, config.Step{Name: "connect", WebSocket: &config.WebSocketStep{
		Action: config.WSActionConnect, URL: "/ws", Connection: "c",
	}})
	if res := client.Do(context.Background(), connect, vars.Scope{}); res.Failed() {
		t.Fatalf("connect result = %+v", res)
	}
	if got := client.OpenWebSockets(); got != 1 {
		t.Fatalf("OpenWebSockets() = %d; want 1", got)
	}

	client.ResetIteration()
	if got := client.OpenWebSockets(); got != 0 {
		t.Errorf("OpenWebSockets() after ResetIteration = %d; want 0", got)
	}
}
