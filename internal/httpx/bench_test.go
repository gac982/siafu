// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gac982/siafu/internal/config"
	"github.com/gac982/siafu/internal/redact"
	"github.com/gac982/siafu/internal/vars"
)

func BenchmarkClientDo(b *testing.B) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	target := targetFor(srv.URL)
	transport, err := NewTransport(target, 20)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = transport.Close() })
	client, err := NewClient(target, transport, redact.New(nil))
	if err != nil {
		b.Fatal(err)
	}

	plan, err := Prepare(&config.Config{
		Target: target,
		Scenarios: []config.Scenario{{Name: "bench", Steps: []config.Step{{
			Name:    "get",
			Request: config.Request{Method: "GET", URL: "/"},
			Expect:  config.Expect{Status: config.StatusCodes{200}},
		}}}},
	})
	if err != nil {
		b.Fatal(err)
	}
	step := plan.Scenarios[0].Steps[0]
	scope := vars.Scope{}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := client.Do(context.Background(), step, scope)
		if result.Failed() {
			b.Fatalf("step failed: %+v", result)
		}
	}
}
