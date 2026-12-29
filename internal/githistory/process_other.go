//go:build !windows

package githistory

import "syscall"

func hiddenProcess() *syscall.SysProcAttr {
	return nil
}
