// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package orchestrator

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/gac982/siafu/internal/config"
	"github.com/gac982/siafu/internal/engine"
	"github.com/gac982/siafu/internal/logbuf"
	"github.com/gac982/siafu/internal/metrics"
	"github.com/gac982/siafu/internal/sysmetrics"
)

type fakeTUIProgram struct {
	quit  chan struct{}
	sends []tea.Msg
}

func (p *fakeTUIProgram) Send(msg tea.Msg) { p.sends = append(p.sends, msg) }
func (p *fakeTUIProgram) Quit() {
	select {
	case <-p.quit:
	default:
		close(p.quit)
	}
}
func (p *fakeTUIProgram) Run() (tea.Model, error) { return nil, nil }

func TestRunTUIProgramDonePreservesResult(t *testing.T) {
	cfg := orchConfig("http://127.0.0.1:1", config.Thresholds{}, nil)
	loadEngine, err := engine.New(cfg, engine.Options{Seed: 1, Logger: engine.NopLogger{}})
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan engine.Result, 1)
	run := &engine.Run{
		Snapshots: make(chan metrics.Snapshot),
		Done:      done,
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		done <- engine.Result{
			Seed:    42,
			Aborted: true,
			Snapshot: metrics.Snapshot{
				StartedAt: time.Now(),
			},
		}
	}()

	fake := &fakeTUIProgram{quit: make(chan struct{})}
	old := newTUIProgram
	t.Cleanup(func() { newTUIProgram = old })
	newTUIProgram = func(tea.Model, ...tea.ProgramOption) tuiProgram { return fake }

	rep, code := runTUI(
		context.Background(),
		func() {},
		cfg,
		loadEngine,
		run,
		nil,
		&sysmetrics.Accumulator{},
		logbuf.New(10),
		&atomic.Bool{},
		nil,
		Options{Stderr: io.Discard},
	)

	if rep.StartedAt.IsZero() {
		t.Fatal("report lost the run result on programDone")
	}
	if rep.Seed != 42 {
		t.Fatalf("report seed = %d; want 42", rep.Seed)
	}
	if !rep.Aborted {
		t.Fatal("report should be aborted")
	}
	if code != 130 {
		t.Fatalf("code = %d; want 130", code)
	}
}
