//go:build !windows

package sandbox

import (
	"fmt"
	"os"
	"syscall"
)

// lockFile acquires a cross-process exclusive file lock on Unix/Linux/macOS via flock(LOCK_EX).
func lockFile(f *os.File) error {
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("sandbox: flock LOCK_EX failed: %w", err)
	}
	return nil
}

// unlockFile releases the Unix cross-process exclusive file lock.
func unlockFile(f *os.File) error {
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_UN); err != nil {
		return fmt.Errorf("sandbox: flock LOCK_UN failed: %w", err)
	}
	return nil
}
