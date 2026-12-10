// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Siafu contributors

//go:build unix

package results

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func (s *Store) flock(mode lockMode, fn func() error) error {
	file, err := os.OpenFile(filepath.Join(s.Dir, ".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("abrir lock: %w", err)
	}
	defer file.Close()
	how := unix.LOCK_EX
	if mode == lockShared {
		how = unix.LOCK_SH
	}
	if err := unix.Flock(int(file.Fd()), how); err != nil {
		return fmt.Errorf("bloquear resultados: %w", err)
	}
	defer func() { _ = unix.Flock(int(file.Fd()), unix.LOCK_UN) }()
	return fn()
}
