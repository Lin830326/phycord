//go:build !windows

package sandbox

import (
	"fmt"
	"os"
	"syscall"
)

// lockFile 在 Unix/Linux/macOS 透過 flock(LOCK_EX) 取得跨行程排他檔案鎖。
func lockFile(f *os.File) error {
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("sandbox: flock LOCK_EX failed: %w", err)
	}
	return nil
}

// unlockFile 釋放 Unix 跨行程排他檔案鎖。
func unlockFile(f *os.File) error {
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_UN); err != nil {
		return fmt.Errorf("sandbox: flock LOCK_UN failed: %w", err)
	}
	return nil
}
