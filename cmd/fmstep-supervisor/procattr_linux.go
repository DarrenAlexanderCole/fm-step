package main

import "syscall"

// appProcAttr: the app gets its own process group and is killed if the
// supervisor dies.
func appProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
}
