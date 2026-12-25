//go:build windows

package runtime

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	createNoWindow = 0x08000000
	cpOEMCP        = 1
)

var (
	kernel32DLL             = windows.NewLazySystemDLL("kernel32.dll")
	procMultiByteToWideChar = kernel32DLL.NewProc("MultiByteToWideChar")
	procGetOEMCP            = kernel32DLL.NewProc("GetOEMCP")
)

func shellCommand(line string) *exec.Cmd {
	shell := os.Getenv("ComSpec")
	if shell == "" {
		shell = "cmd.exe"
	}
	// Pass the raw command line via SysProcAttr.CmdLine with `/S /C "..."` so Go's
	// CommandLineToArgvW escaping never corrupts embedded double quotes (e.g.
	// `findstr "FAIL"`, `git commit -m "msg"`, or quoted paths with spaces).
	// /S strips only the wrapping quotes this helper adds.
	cmd := exec.Command(shell)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
		CmdLine:       windowsShellCmdLine(shell, line),
	}
	return cmd
}

func setSysProcAttr(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= createNoWindow
}

func killProcess(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	k := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(cmd.Process.Pid))
	k.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	_ = k.Run()
	_ = cmd.Process.Kill()
}

func mergeEnvPath(base string) string { return base }

func consoleOutputCodePage() uint32 {
	if cp, err := windows.GetConsoleOutputCP(); err == nil && cp != 0 {
		return cp
	}
	r0, _, _ := procGetOEMCP.Call()
	if r0 != 0 {
		return uint32(r0)
	}
	return cpOEMCP
}

// decodeConsoleOutput converts Windows console output to UTF-8. Valid UTF-8 is
// kept as-is, including a truncated trailing multibyte sequence. Other buffers
// are decoded with the console output / OEM code page, which matches cmd.exe
// more closely than CP_ACP.
func decodeConsoleOutput(raw []byte) string {
	return decodeConsoleBytes(raw, decodeLegacyConsole)
}

func decodeLegacyConsole(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	cp := uintptr(consoleOutputCodePage())
	n, _, _ := procMultiByteToWideChar.Call(
		cp,
		0,
		uintptr(unsafe.Pointer(&raw[0])),
		uintptr(len(raw)),
		0,
		0,
	)
	if n == 0 {
		return string(raw)
	}
	buf := make([]uint16, n)
	written, _, _ := procMultiByteToWideChar.Call(
		cp,
		0,
		uintptr(unsafe.Pointer(&raw[0])),
		uintptr(len(raw)),
		uintptr(unsafe.Pointer(&buf[0])),
		n,
	)
	if written == 0 {
		return string(raw)
	}
	// utf16.Decode keeps embedded NULs; UTF16ToString would stop at the first 0.
	return string(utf16.Decode(buf[:written]))
}
