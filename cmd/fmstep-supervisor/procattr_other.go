//go:build !linux

package main

import "syscall"

// appProcAttr: host builds for the recovery tests (macOS has no Pdeathsig).
func appProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}
