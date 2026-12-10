// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package engine

import (
	"context"
	"testing"
	"time"

	"github.com/gac982/siafu/internal/config"
	"github.com/gac982/siafu/internal/httpx"
)

func TestOpenLoopClosesTransport(t *testing.T) {
	srv, _ := fastServer(t)
	cfg := openEngineConfig(srv.URL, 50, 5, 100*time.Millisecond)
	e, err := New(cfg, Options{
		Seed:          1,
		SnapshotEvery: 50 * time.Millisecond,
		TickEvery:     10 * time.Millisecond,
		StopGrace:     time.Second,
		Logger:        NopLogger{},
	})
	if err != nil {
		t.Fatal(err)
	}
	waitResult(t, e.Start(context.Background()), 3*time.Second)
	if !e.transport.IsClosed() {
		t.Fatal("open-loop run did not close the shared transport")
	}
}

func TestNewClosesTransportOnVarError(t *testing.T) {
	old := newTransport
	t.Cleanup(func() { newTransport = old })

	tr, err := httpx.NewTransport(config.Target{BaseURL: "http://127.0.0.1"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	newTransport = func(config.Target, int, int) (*httpx.Transport, error) {
		return tr, nil
	}

	cfg := engineConfig("http://127.0.0.1", nil)
	cfg.Vars = map[string]string{"bad": "${"}
	if _, err := New(cfg, Options{Logger: NopLogger{}}); err == nil {
		t.Fatal("New() = nil error, want invalid variable error")
	}
	if !tr.IsClosed() {
		t.Fatal("New() did not close the transport after an initialization error")
	}
}
