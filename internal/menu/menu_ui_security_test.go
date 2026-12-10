// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package menu

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestUIHistorySanitizesNames(t *testing.T) {
	deps := testDeps(t)
	seedHistoryRun(t, deps.resultsDir, "\x1b]0;evil\x07demo", "closed", "PASS")

	m := openMain(t, newApp(deps), "Ver corridas anteriores")
	view := m.View().Content
	if strings.Contains(view, "\x1b]0;") || strings.ContainsRune(view, 0x07) {
		t.Errorf("vista con controles: %q", view)
	}
	m = updateApp(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	view = m.View().Content
	if strings.Contains(view, "\x1b]0;") || strings.ContainsRune(view, 0x07) {
		t.Errorf("detalle con controles: %q", view)
	}
}

func TestUIRunSanitizesSummary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "evil.yaml")
	data := `version: 1
name: "evil \u001b[31mred"
target:
  base_url: "http://127.0.0.1:1"
  timeout: 1s
load:
  stages:
    - {duration: 1s, target_vus: 1}
scenarios:
  - name: home
    steps:
      - name: portada
        request: {method: GET, url: /}
`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	deps := testDeps(t)
	deps.candidates = func() []string { return []string{path} }
	m := openMain(t, newApp(deps), "Ejecutar una prueba")
	m = updateApp(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if view := m.View().Content; strings.Contains(view, "\x1b[31mred") {
		t.Errorf("resumen con ESC: %q", view)
	}
}
