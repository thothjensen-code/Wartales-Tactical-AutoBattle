//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var u32 = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")
var createWindow = u32.NewProc("CreateWindowExW")
var send = u32.NewProc("SendMessageW")
var setText = u32.NewProc("SetWindowTextW")
var getText = u32.NewProc("GetWindowTextW")
var msgBox = u32.NewProc("MessageBoxW")
var defProc = u32.NewProc("DefWindowProcW")
var instance, win, pathBox, immuneBox, summonBox, statusBox, font uintptr

const (
	idBrowse  = 101
	idDetect  = 102
	idInstall = 103
	idRestore = 104
	idLaunch  = 105
	idCheck   = 106
)

type point struct{ X, Y int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type wndClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	SmallIcon                          uintptr
}
type browseInfo struct {
	Owner, Root      uintptr
	Display          *uint16
	Title            *uint16
	Flags            uint32
	Callback, LParam uintptr
	Image            int32
}

func control(class, text string, style, ex uintptr, x, y, w, h, id int) uintptr {
	r, _, _ := createWindow.Call(ex, wp(class), wp(text), style|0x50000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), win, uintptr(id), instance, 0)
	if font != 0 {
		send.Call(r, 0x30, font, 1)
	}
	return r
}
func label(s string, x, y, w, h int)   { control("STATIC", s, 0, 0, x, y, w, h, 0) }
func btn(s string, x, y, w, h, id int) { control("BUTTON", s, 0x10000, 0, x, y, w, h, id) }
func text(h uintptr) string {
	b := make([]uint16, 32768)
	getText.Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return strings.TrimSpace(syscall.UTF16ToString(b))
}
func set(h uintptr, s string) { setText.Call(h, wp(s)) }
func status(s string) {
	set(statusBox, strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n"))
}
func chosen(h uintptr) bool { r, _, _ := send.Call(h, 0xf0, 0, 0); return r == 1 }
func alert(s string)        { msgBox.Call(win, wp(s), wp("Wartales Auto-Battle"), 0x10) }
func gameDir() string       { return strings.Trim(strings.TrimSpace(text(pathBox)), "\"") }
func exists(p string) bool  { s, e := os.Stat(p); return e == nil && !s.IsDir() }
func detect() string {
	roots := []string{filepath.Join(os.Getenv("ProgramFiles(x86)"), "Steam"), filepath.Join(os.Getenv("ProgramFiles"), "Steam")}
	for _, reg := range []struct{ key, name string }{{`HKCU\Software\Valve\Steam`, "SteamPath"}, {`HKLM\SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"}, {`HKLM\SOFTWARE\Valve\Steam`, "InstallPath"}} {
		b, e := hidden(exec.Command("reg", "query", reg.key, "/v", reg.name)).Output()
		if e == nil {
			for _, l := range strings.Split(string(b), "\n") {
				if i := strings.Index(l, "REG_SZ"); i >= 0 {
					roots = append(roots, strings.TrimSpace(l[i+6:]))
				}
			}
		}
	}
	libraries := append([]string(nil), roots...)
	rx := regexp.MustCompile(`(?i)"path"\s+"([^"\r\n]+)"`)
	for _, r := range roots {
		if b, e := os.ReadFile(filepath.Join(r, "steamapps", "libraryfolders.vdf")); e == nil {
			for _, m := range rx.FindAllStringSubmatch(string(b), -1) {
				libraries = append(libraries, strings.ReplaceAll(m[1], `\\`, `\`))
			}
		}
	}
	for _, root := range libraries {
		p := filepath.Join(root, "steamapps", "common", "Wartales")
		if exists(gameFile(p)) {
			return p
		}
	}
	return ""
}
func inspect() {
	d := gameDir()
	b, e := readGame(d)
	if e != nil {
		status("Select the Wartales installation folder containing hlboot.dat.\n" + e.Error())
		return
	}
	s := classify(b)
	back := "No verified original backup found"
	if digest(b) == data.SHA {
		back = "Original game file available; backup will be created on install"
	} else if _, e := original(d, b); e == nil {
		back = "Verified original backup available"
	}
	for k, v := range data.Variants {
		if digest(b) == v.SHA {
			send.Call(summonBox, 0xf1, uintptr(k[0]-'0'), 0)
			send.Call(immuneBox, 0xf1, uintptr(k[1]-'0'), 0)
			break
		}
	}
	status(s + "\n" + back + "\nOnly the exact supported game build can be patched.")
}
func browse() {
	var display [260]uint16
	bi := browseInfo{Owner: win, Display: &display[0], Title: wide("Select the Wartales folder containing hlboot.dat"), Flags: 0x41}
	p, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	if p == 0 {
		return
	}
	defer ole.NewProc("CoTaskMemFree").Call(p)
	var out [32768]uint16
	r, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(p, uintptr(unsafe.Pointer(&out[0])))
	if r != 0 {
		set(pathBox, syscall.UTF16ToString(out[:]))
		inspect()
	}
}
func runAction(f func() (string, error)) {
	status("Checking game file and patch...")
	u32.NewProc("UpdateWindow").Call(win)
	s, e := f()
	if e != nil {
		status("No successful change: " + e.Error())
		alert(e.Error())
		return
	}
	status(s)
}
func launch() {
	d := gameDir()
	b, e := readGame(d)
	if e != nil {
		alert(e.Error())
		return
	}
	if !known(b) {
		alert("This file is not recognized by the launcher. Verify your game files or launch separately through Steam.")
		return
	}
	if e = ensureClosed(); e != nil {
		alert(e.Error())
		return
	}
	r, _, _ := shell.NewProc("ShellExecuteW").Call(win, wp("open"), wp("steam://rungameid/1527950"), 0, 0, 1)
	if r <= 32 {
		alert("Could not start Steam. Launch Wartales from your Steam library.")
		return
	}
	status("Steam launch requested. F8 toggles auto-battle outside combat.")
}
func wndProc(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 1:
		win = h
		font, _, _ = gdi.NewProc("CreateFontW").Call(uintptr(uint32(0xfffffff0)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, wp("Segoe UI"))
		label("WARTALES  /  TACTICAL AUTO-BATTLE", 22, 17, 565, 23)
		label("V1.0 public beta  |  Native combat AI, optional automation", 22, 44, 565, 24)
		label("Game installation folder", 22, 83, 565, 23)
		pathBox = control("EDIT", "", 0x10080, 0x200, 22, 108, 458, 28, 0)
		btn("Browse...", 488, 108, 100, 28, idBrowse)
		btn("Detect Steam", 22, 145, 118, 29, idDetect)
		btn("Check version", 150, 145, 118, 29, idCheck)
		label("Gameplay options", 22, 188, 565, 22)
		immuneBox = control("BUTTON", "Friendly-fire damage immunity (recommended)", 0x10003, 0, 22, 216, 565, 25, 0)
		send.Call(immuneBox, 0xf1, 1, 0)
		summonBox = control("BUTTON", "Autonomous summoned reinforcements (experimental)", 0x10003, 0, 22, 243, 565, 25, 0)
		label("Manual combat at launch. F8 toggle / F9 manual / F10 auto.", 22, 279, 565, 23)
		btn("Install / update", 22, 313, 170, 36, idInstall)
		btn("Restore original", 202, 313, 170, 36, idRestore)
		btn("Launch Wartales", 382, 313, 206, 36, idLaunch)
		label("Status", 22, 363, 565, 22)
		statusBox = control("EDIT", "", 0x200844, 0x200, 22, 389, 566, 99, 0)
		if d := detect(); d != "" {
			set(pathBox, d)
			inspect()
		} else {
			status("Game not automatically detected. Browse to your Wartales installation folder.")
		}
		return 0
	case 0x111:
		if w>>16 == 0 {
			switch int(w & 0xffff) {
			case idBrowse:
				browse()
			case idDetect:
				if d := detect(); d != "" {
					set(pathBox, d)
					inspect()
				} else {
					status("Steam installation not found automatically. Select the folder manually.")
				}
			case idCheck:
				inspect()
			case idInstall:
				runAction(func() (string, error) { return install(gameDir(), chosen(summonBox), chosen(immuneBox)) })
			case idRestore:
				runAction(func() (string, error) { return restore(gameDir()) })
			case idLaunch:
				launch()
			}
			return 0
		}
	case 2:
		if font != 0 {
			gdi.NewProc("DeleteObject").Call(font)
		}
		u32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := defProc.Call(h, uintptr(m), w, l)
	return r
}
func main() {
	// Keep all Win32 message processing on the same OS thread.
	guiMain()
}
func guiMain() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	instance, _, _ = k32.NewProc("GetModuleHandleW").Call(0)
	ole.NewProc("CoInitializeEx").Call(0, 2)
	defer ole.NewProc("CoUninitialize").Call()
	u32.NewProc("SetProcessDPIAware").Call()
	cursor, _, _ := u32.NewProc("LoadCursorW").Call(0, 32512)
	c := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Proc: syscall.NewCallback(wndProc), Instance: instance, Cursor: cursor, Background: 16, Class: wide("WartalesAutoBattleLauncher")}
	r, _, e := u32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c)))
	if r == 0 {
		alert(fmt.Sprint(e))
		return
	}
	h, _, e := createWindow.Call(0, wp("WartalesAutoBattleLauncher"), wp("Wartales Tactical Auto-Battle | V1.0 Beta"), 0x00ca0000, 100, 100, 630, 550, 0, 0, instance, 0)
	if h == 0 {
		alert(fmt.Sprint(e))
		return
	}
	u32.NewProc("ShowWindow").Call(h, 5)
	u32.NewProc("UpdateWindow").Call(h)
	var m msg
	for {
		r, _, _ := u32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		u32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		u32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
}
