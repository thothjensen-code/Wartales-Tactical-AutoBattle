//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

var k32 = syscall.NewLazyDLL("kernel32.dll")
var moveFile = k32.NewProc("MoveFileExW")

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func wp(s string) uintptr   { return uintptr(unsafe.Pointer(wide(s))) }
func replaceFile(src, dst string) error {
	r, _, e := moveFile.Call(wp(src), wp(dst), 9)
	if r == 0 {
		return fmt.Errorf("Cannot replace game file: %v. Close Wartales and check folder permissions", e)
	}
	return nil
}
func hidden(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}
func ensureClosed() error {
	b, e := hidden(exec.Command("tasklist", "/FI", "IMAGENAME eq Wartales.exe", "/FO", "CSV", "/NH")).Output()
	if e != nil {
		return fmt.Errorf("Could not check whether Wartales is running: %v", e)
	}
	if strings.Contains(strings.ToLower(string(b)), "wartales.exe") {
		return fmt.Errorf("Close Wartales before installing or restoring the mod")
	}
	return nil
}
