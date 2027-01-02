//go:build windows

package main

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

func environ() []string { return os.Environ() }

// hideWindow 避免 Windows 下每次启动 claude 弹出一个控制台窗口。
func hideWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags = 0x08000000
}

// newCmdExe 用原始命令行启动 cmd.exe：Go 默认给参数加 \" 转义，cmd.exe 不认。
func newCmdExe(cmdline string) *exec.Cmd {
	c := exec.Command("cmd.exe")
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: cmdline, HideWindow: true, CreationFlags: 0x08000000}
	return c
}

// killTree 结束进程树（claude 可能会拉起子进程）。
func killTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
}
