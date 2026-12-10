//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// detach lets the app outlive the conversation that started it.
func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func hide(c *exec.Cmd) {}
