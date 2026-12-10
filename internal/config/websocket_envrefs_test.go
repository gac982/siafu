// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package config

import (
	"strings"
	"testing"
)

func TestEnvRefsIncludesWebSocket(t *testing.T) {
	cfg := validConfig(t)
	cfg.Scenarios[0].Steps = append(cfg.Scenarios[0].Steps, Step{
		Name: "ws",
		WebSocket: &WebSocketStep{
			Action:     WSActionConnect,
			Connection: "default",
			URL:        "${ENV:WS_URL}",
			Headers:    map[string]string{"Authorization": "Bearer ${ENV:WS_TOKEN}"},
		},
	})
	cfg.Scenarios[0].Steps = append(cfg.Scenarios[0].Steps, Step{
		Name: "send",
		WebSocket: &WebSocketStep{
			Action:     WSActionSend,
			Connection: "default",
			Text:       "${ENV:WS_TEXT}",
		},
	})

	refs := cfg.EnvRefs()
	got := strings.Join(refs, ",")
	for _, want := range []string{"WS_URL", "WS_TOKEN", "WS_TEXT"} {
		if !strings.Contains(got, want) {
			t.Errorf("EnvRefs() = %v; missing %s", refs, want)
		}
	}
}
