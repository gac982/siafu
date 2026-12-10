// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

package engine

import "testing"

func TestRetireSurplusIgnoresRetiringVUs(t *testing.T) {
	active := make(map[int]*vuHandle)
	for i := 0; i < 18; i++ {
		active[i] = &vuHandle{retire: make(chan struct{})}
	}
	for i := 18; i < 20; i++ {
		handle := &vuHandle{retire: make(chan struct{}), retiring: true}
		close(handle.retire)
		active[i] = handle
	}

	queue := make([]int, 0, 18)
	for i := 0; i < 18; i++ {
		queue = append(queue, i)
	}
	working := 18

	retireSurplusQueue(active, &queue, &working, 19)
	if working != 18 || len(queue) != 18 {
		t.Fatalf("working/queue = %d/%d; want 18/18", working, len(queue))
	}

	retireSurplusQueue(active, &queue, &working, 17)
	if working != 17 || len(queue) != 17 {
		t.Fatalf("working/queue after retire = %d/%d; want 17/17", working, len(queue))
	}

	closed := 0
	for _, handle := range active {
		select {
		case <-handle.retire:
			closed++
		default:
		}
	}
	if closed != 3 {
		t.Fatalf("closed %d retire channels; want 3 (2 already retiring + 1 surplus)", closed)
	}
}
