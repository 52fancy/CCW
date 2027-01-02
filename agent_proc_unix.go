//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

func environ() []string { return os.Environ() }

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// newCmdExe 仅 Windows 使用（.cmd/.bat 经 cmd.exe 包装）。
func newCmdExe(cmdline string) *exec.Cmd { return exec.Command("cmd.exe", "/c", cmdline) }

// killTree 结束整个进程组。
func killTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	if cmd.SysProcAttr != nil && cmd.SysProcAttr.Setpgid {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		return
	}
	_ = cmd.Process.Kill()
}
