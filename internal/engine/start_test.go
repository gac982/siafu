// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package engine

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestEngineStartConcurrent(t *testing.T) {
	cfg := engineConfig("http://127.0.0.1:1", nil)

	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	now := func() time.Time {
		once.Do(func() {
			close(entered)
			<-release
		})
		return time.Now()
	}

	e, err := New(cfg, Options{
		Seed:          1,
		Now:           now,
		SnapshotEvery: 10 * time.Millisecond,
		TickEvery:     10 * time.Millisecond,
		Logger:        NopLogger{},
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	first := make(chan *Run, 1)
	go func() { first <- e.Start(ctx) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("first Start did not reach the blocking clock")
	}

	second := make(chan *Run, 1)
	go func() { second <- e.Start(ctx) }()

	select {
	case run := <-second:
		t.Fatalf("second Start returned before initialization: %v", run)
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	run1 := <-first
	run2 := <-second
	if run1 == nil || run2 == nil {
		t.Fatalf("Start returned nil: first=%v second=%v", run1, run2)
	}
	if run1 != run2 {
		t.Fatalf("Start returned different runs: %p != %p", run1, run2)
	}

	select {
	case <-run1.Done:
	case <-time.After(2 * time.Second):
		t.Fatal("run did not finish")
	}
}
