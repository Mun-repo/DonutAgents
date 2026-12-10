package main

import (
	"os/exec"
	"syscall"
)

// detach lets the app outlive the conversation that started it, without a console window.
func detach(c *exec.Cmd) {
	const detachedProcess, newGroup = 0x00000008, 0x00000200
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: detachedProcess | newGroup}
}

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
