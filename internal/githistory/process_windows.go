//go:build windows

package githistory

import "syscall"

const createNoWindow = 0x08000000

func hiddenProcess() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
