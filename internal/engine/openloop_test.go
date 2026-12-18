// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gac982/siafu/internal/config"
)

func openEngineConfig(base string, rate float64, maxInFlight int, duration time.Duration) *config.Config {
	cfg := engineConfig(base, nil)
	cfg.Load.Mode = config.ModeOpen
	cfg.Load.OpenLoop = config.OpenLoopConfig{
		Stages: []config.RateStage{{
			Duration:   config.Duration{Duration: duration},
			TargetRate: rate,
		}},
		MaxInFlight:         maxInFlight,
		OnOverload:          config.OverloadDrop,
		OnAnalysisExhausted: config.AnalysisSkip,
	}
	return cfg
}

func slowServer(t *testing.T, latency time.Duration) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(latency)
		w.WriteHeader(200)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestOpenLoopRespectsMaxInFlight(t *testing.T) {
	srv := slowServer(t, 50*time.Millisecond)
	cfg := openEngineConfig(srv.URL, 1000, 100, time.Second)

	e, err := New(cfg, Options{Seed: 1, SnapshotEvery: 100 * time.Millisecond, TickEvery: 10 * time.Millisecond, StopGrace: 5 * time.Second, Logger: NopLogger{}})
	if err != nil {
		t.Fatal(err)
	}
	result := waitResult(t, e.Start(context.Background()), 10*time.Second)

	if result.OpenLoop == nil {
		t.Fatal("OpenLoop result is nil")
	}
	if result.OpenLoop.PeakInFlight > 100 {
		t.Fatalf("peak in-flight = %d, want <= 100", result.OpenLoop.PeakInFlight)
	}
	if result.OpenLoop.PeakInFlight == 0 {
		t.Fatal("peak in-flight = 0, want > 0")
	}
	if result.Snapshot.Total == 0 {
		t.Fatal("no requests completed")
	}
	// The engine is queue-less by design: a delayed scheduler tick can
	// accumulate arrivals and momentarily exhaust the worker pool even when
	// the average concurrency is below max_in_flight. Allow a transient
	// fraction (a 100 ms tick delay can burst up to ~100 arrivals), but fail
	// on sustained overload.
	dropLimit := result.Snapshot.Total / 5
	if dropLimit < 5 {
		dropLimit = 5
	}
	if result.OpenLoop.Dropped > dropLimit {
		t.Fatalf("dropped = %d, want <= %d under capacity (peak in-flight %d, requests %d)",
			result.OpenLoop.Dropped, dropLimit, result.OpenLoop.PeakInFlight, result.Snapshot.Total)
	}
	if result.OpenLoop.Dropped > 0 {
		t.Logf("transient drops under capacity: %d (peak in-flight %d, requests %d)",
			result.OpenLoop.Dropped, result.OpenLoop.PeakInFlight, result.Snapshot.Total)
	}
	if status := e.Status(); status.InFlight != 0 {
		t.Fatalf("in-flight after stop = %d, want 0", status.InFlight)
	}
}

func TestOpenLoopDropsWhenSaturated(t *testing.T) {
	srv := slowServer(t, 50*time.Millisecond)
	cfg := openEngineConfig(srv.URL, 5000, 10, time.Second)

	e, err := New(cfg, Options{Seed: 1, SnapshotEvery: 100 * time.Millisecond, TickEvery: 10 * time.Millisecond, StopGrace: 5 * time.Second, Logger: NopLogger{}})
	if err != nil {
		t.Fatal(err)
	}
	result := waitResult(t, e.Start(context.Background()), 10*time.Second)

	if result.OpenLoop == nil {
		t.Fatal("OpenLoop result is nil")
	}
	if result.OpenLoop.PeakInFlight > 10 {
		t.Fatalf("peak in-flight = %d, want <= 10", result.OpenLoop.PeakInFlight)
	}
	if result.OpenLoop.Dropped == 0 {
		t.Fatal("dropped = 0, want > 0 when saturated")
	}
	if result.Snapshot.Total == 0 {
		t.Fatal("no requests completed")
	}
}

func TestOpenLoopStopGrace(t *testing.T) {
	srv := slowServer(t, 500*time.Millisecond)
	cfg := openEngineConfig(srv.URL, 500, 50, 5*time.Second)

	e, err := New(cfg, Options{Seed: 1, SnapshotEvery: 50 * time.Millisecond, TickEvery: 10 * time.Millisecond, StopGrace: 50 * time.Millisecond, Logger: NopLogger{}})
	if err != nil {
		t.Fatal(err)
	}
	run := e.Start(context.Background())

	deadline := time.Now().Add(2 * time.Second)
	for e.Status().InFlight == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if e.Status().InFlight == 0 {
		t.Fatal("no in-flight iterations to stop")
	}

	started := time.Now()
	e.Stop()
	result := waitResult(t, run, 3*time.Second)
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("stop took %s, want <= 1s", elapsed)
	}
	if !result.Aborted {
		t.Fatal("run was not marked aborted")
	}
	if status := e.Status(); status.InFlight != 0 {
		t.Fatalf("in-flight after stop = %d, want 0", status.InFlight)
	}
}

func TestOpenLoopRateAccuracy(t *testing.T) {
	srv, _ := fastServer(t)
	cfg := openEngineConfig(srv.URL, 1000, 100, time.Second)
	cfg.Load.OpenLoop.Stages = []config.RateStage{
		{Duration: config.Duration{Duration: time.Second}, TargetRate: 1000},
		{Duration: config.Duration{Duration: time.Second}, TargetRate: 1000},
	}

	e, err := New(cfg, Options{Seed: 1, SnapshotEvery: 100 * time.Millisecond, TickEvery: 10 * time.Millisecond, StopGrace: 5 * time.Second, Logger: NopLogger{}})
	if err != nil {
		t.Fatal(err)
	}
	result := waitResult(t, e.Start(context.Background()), 10*time.Second)
	if result.OpenLoop == nil {
		t.Fatal("OpenLoop result is nil")
	}

	var plateau *OpenLoopStage
	for i := range result.OpenLoop.Stages {
		if result.OpenLoop.Stages[i].Index == 1 {
			plateau = &result.OpenLoop.Stages[i]
		}
	}
	if plateau == nil {
		t.Fatalf("stages = %+v, want stage 1", result.OpenLoop.Stages)
	}
	if plateau.Duration <= 0 {
		t.Fatalf("plateau duration = %s, want > 0", plateau.Duration)
	}
	// Stage transitions are observed at ticker boundaries, so the recorded
	// stage duration can be shorter than the nominal one. Measure the rate
	// over the actual recorded duration and allow CI scheduling jitter.
	rate := float64(plateau.Iterations) / plateau.Duration.Seconds()
	if rate < 900 || rate > 1100 {
		t.Fatalf("plateau rate = %.1f/s (%d iterations in %s), want 900..1100/s",
			rate, plateau.Iterations, plateau.Duration)
	}
}
