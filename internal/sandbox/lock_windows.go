//go:build windows

package sandbox

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32DLL      = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = kernel32DLL.NewProc("LockFileEx")
	procUnlockFileEx = kernel32DLL.NewProc("UnlockFileEx")
)

const lockfileExclusiveLock = 0x00000002

// lockFile 在 Windows 透過 kernel32.dll LockFileEx 取得跨行程排他檔案鎖（鎖定第 0..1 byte）。
func lockFile(f *os.File) error {
	var overlapped syscall.Overlapped
	r1, _, err := procLockFileEx.Call(
		f.Fd(),
		uintptr(lockfileExclusiveLock),
		0,
		1,
		0,
		uintptr(unsafe.Pointer(&overlapped)),
	)
	if r1 == 0 {
		return fmt.Errorf("sandbox: LockFileEx failed: %w", err)
	}
	return nil
}

// unlockFile 釋放 Windows 跨行程排他檔案鎖。
func unlockFile(f *os.File) error {
	var overlapped syscall.Overlapped
	r1, _, err := procUnlockFileEx.Call(
		f.Fd(),
		0,
		1,
		0,
		uintptr(unsafe.Pointer(&overlapped)),
	)
	if r1 == 0 {
		return fmt.Errorf("sandbox: UnlockFileEx failed: %w", err)
	}
	return nil
}
