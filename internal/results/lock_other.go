// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

//go:build !unix

package results

// flock relies on the in-process RWMutex on platforms without flock.
func (s *Store) flock(_ lockMode, fn func() error) error { return fn() }
