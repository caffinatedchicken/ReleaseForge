// Package winui is a very small Win32 layer for Release Forge's two windows:
// a window, plain controls, keyboard navigation, file/folder pickers and
// message boxes. Standard library only.
package winui

import (
	"syscall"
	"unsafe"
)

type HWND = uintptr

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pIsDialogMessageW   = user32.NewProc("IsDialogMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pPostMessageW       = user32.NewProc("PostMessageW")
	pSetWindowTextW     = user32.NewProc("SetWindowTextW")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pGetWindowTextLenW  = user32.NewProc("GetWindowTextLengthW")
	pMoveWindow         = user32.NewProc("MoveWindow")
	pEnableWindow       = user32.NewProc("EnableWindow")
	pSetFocus           = user32.NewProc("SetFocus")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pDestroyWindow      = user32.NewProc("DestroyWindow")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pLoadIconW          = user32.NewProc("LoadIconW")
	pGetDpiForSystem    = user32.NewProc("GetDpiForSystem")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pShowWindow         = user32.NewProc("ShowWindow")
	pGetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")
	pGetUserUILang      = kernel32.NewProc("GetUserDefaultUILanguage")
	pCreateFontW        = gdi32.NewProc("CreateFontW")
	pGetOpenFileNameW   = comdlg32.NewProc("GetOpenFileNameW")
	pSHBrowseForFolderW = shell32.NewProc("SHBrowseForFolderW")
	pSHGetPathFromIDW   = shell32.NewProc("SHGetPathFromIDListW")
	pCoTaskMemFree      = ole32.NewProc("CoTaskMemFree")
	pCoInitializeEx     = ole32.NewProc("CoInitializeEx")
)

// Messages and styles used by the programs.
const (
	WmCreate   = 0x0001
	WmDestroy  = 0x0002
	WmSize     = 0x0005
	WmClose    = 0x0010
	WmCommand  = 0x0111
	WmSetFont  = 0x0030
	BnClicked  = 0
	BmGetCheck = 0x00F0
	EmSetSel   = 0x00B1
	EmLimit    = 0x00C5
	IDOK       = 1
	IDCANCEL   = 2

	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsTabStop     = 0x00010000
	wsVScroll     = 0x00200000
	wsBorder      = 0x00800000
	wsOverlapped  = 0x00CF0000
	wsCaptionDlg  = 0x00C80000 | 0x00080000 // WS_CAPTION | WS_SYSMENU
	wsExClientEdg = 0x00000200
	esAutoHScroll = 0x0080
	esMultiline   = 0x0004
	esReadOnly    = 0x0800
	esPassword    = 0x0020
	esAutoVScroll = 0x0040
	bsDefPush     = 0x0001
	bsAutoCheck   = 0x0003
	ssLeft        = 0x0000
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      [2]int32
}

var (
	font uintptr
	dpi  = 96
	// Lang is "da" when Windows' UI language is Danish, else "en".
	Lang = "en"
)

// Init prepares DPI, font and language. Call once from main.
func Init() {
	pSetProcessDPIAware.Call()
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d != 0 {
			dpi = int(d)
		}
	}
	if l, _, _ := pGetUserUILang.Call(); l&0x3FF == 0x06 {
		Lang = "da"
	}
	font, _, _ = pCreateFontW.Call(uintptr(int(-S(12))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(U16("Segoe UI"))))
	pCoInitializeEx.Call(0, 2) // apartment threaded, for the folder picker
}

// S scales a 96-dpi size.
func S(x int) int { return x * dpi / 96 }

// U16 makes a NUL-terminated UTF-16 string.
func U16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// Post posts a message (safe from any goroutine).
func Post(h HWND, m uint32, w, l uintptr) { pPostMessageW.Call(h, uintptr(m), w, l) }

// WmApp is the first private message number.
const WmApp = 0x8000

// Send sends a message.
func Send(h HWND, m uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(h, uintptr(m), w, l)
	return r
}

// NewWindow registers a class and creates a top-level window. dialog = a
// fixed-size window with only a close box.
func NewWindow(class, title string, w, h int, dialog bool, proc func(HWND, uint32, uintptr, uintptr) (uintptr, bool)) HWND {
	inst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512)
	icon, _, _ := pLoadIconW.Call(inst, 1)
	cb := syscall.NewCallback(func(h HWND, m uint32, wp, lp uintptr) uintptr {
		if r, done := proc(h, m, wp, lp); done {
			return r
		}
		r, _, _ := pDefWindowProcW.Call(h, uintptr(m), wp, lp)
		return r
	})
	wc := wndClassEx{WndProc: cb, Instance: inst, Cursor: cursor, Icon: icon, IconSm: icon, Background: 16, ClassName: U16(class)}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	style := uintptr(wsOverlapped)
	if dialog {
		style = wsCaptionDlg
	}
	hw, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(U16(class))), uintptr(unsafe.Pointer(U16(title))),
		style, 0x80000000, 0x80000000, uintptr(S(w)), uintptr(S(h)), 0, 0, inst, 0)
	return hw
}

// Show makes a window visible.
func Show(h HWND) { pShowWindow.Call(h, 1) }

func child(parent HWND, class, text string, style, ex uintptr, id int) HWND {
	h, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(U16(class))), uintptr(unsafe.Pointer(U16(text))),
		wsChild|wsVisible|style, 0, 0, 10, 10, parent, uintptr(id), 0, 0)
	Send(h, WmSetFont, font, 1)
	return h
}

// Label, Edit, Password, Memo, Button, DefButton and Check create controls.
func Label(p HWND, text string) HWND { return child(p, "STATIC", text, ssLeft, 0, 0) }
func Edit(p HWND, id int) HWND {
	return child(p, "EDIT", "", wsTabStop|esAutoHScroll, wsExClientEdg, id)
}
func Password(p HWND, id int) HWND {
	return child(p, "EDIT", "", wsTabStop|esAutoHScroll|esPassword, wsExClientEdg, id)
}
func Memo(p HWND, id int) HWND {
	h := child(p, "EDIT", "", wsTabStop|esMultiline|esReadOnly|esAutoVScroll|wsVScroll, wsExClientEdg, id)
	Send(h, EmLimit, 0, 0)
	return h
}
func Button(p HWND, text string, id int) HWND {
	return child(p, "BUTTON", text, wsTabStop, 0, id)
}
func DefButton(p HWND, text string, id int) HWND {
	return child(p, "BUTTON", text, wsTabStop|bsDefPush, 0, id)
}
func Check(p HWND, text string, id int) HWND {
	return child(p, "BUTTON", text, wsTabStop|bsAutoCheck, 0, id)
}

// Checked reports a checkbox state.
func Checked(h HWND) bool { return Send(h, BmGetCheck, 0, 0) == 1 }

// Move places a control (96-dpi units are NOT applied – pass scaled values).
func Move(h HWND, x, y, w, hgt int) {
	pMoveWindow.Call(h, uintptr(x), uintptr(y), uintptr(w), uintptr(hgt), 1)
}

// Enable enables or disables a control.
func Enable(h HWND, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	pEnableWindow.Call(h, v)
}

// Focus sets keyboard focus.
func Focus(h HWND) { pSetFocus.Call(h) }

// SetText sets a control's text; Text reads it.
func SetText(h HWND, s string) { pSetWindowTextW.Call(h, uintptr(unsafe.Pointer(U16(s)))) }
func Text(h HWND) string {
	n, _, _ := pGetWindowTextLenW.Call(h)
	b := make([]uint16, n+1)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&b[0])), n+1)
	return syscall.UTF16ToString(b)
}

// TakeSecret reads an edit's text and clears the control. The returned Go
// string cannot be wiped from memory – best effort, said in the docs.
func TakeSecret(h HWND) string {
	n, _, _ := pGetWindowTextLenW.Call(h)
	b := make([]uint16, n+1)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&b[0])), n+1)
	s := syscall.UTF16ToString(b)
	for i := range b {
		b[i] = 0
	}
	SetText(h, "")
	return s
}

// ClientSize returns the inner size of a window.
func ClientSize(h HWND) (int, int) {
	var r [4]int32
	pGetClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return int(r[2]), int(r[3])
}

// Info, Warn and Ask show message boxes.
func Info(owner HWND, title, text string) { box(owner, title, text, 0x40) }
func Warn(owner HWND, title, text string) { box(owner, title, text, 0x30) }
func Ask(owner HWND, title, text string) bool {
	return box(owner, title, text, 0x4|0x20|0x100) == 6 // YESNO | QUESTION | DEFBUTTON2 → IDYES
}
func box(owner HWND, title, text string, flags uintptr) uintptr {
	r, _, _ := pMessageBoxW.Call(owner, uintptr(unsafe.Pointer(U16(text))), uintptr(unsafe.Pointer(U16(title))), flags)
	return r
}

// Close destroys a window; Quit ends the loop.
func Close(h HWND) { pDestroyWindow.Call(h) }
func Quit()        { pPostQuitMessage.Call(0) }

// Run is the message loop with Tab/Enter/Esc handling.
func Run(main HWND) {
	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if d, _, _ := pIsDialogMessageW.Call(main, uintptr(unsafe.Pointer(&m))); d != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

type openFileName struct {
	Size          uint32
	Owner         uintptr
	Instance      uintptr
	Filter        *uint16
	CustomFilter  *uint16
	MaxCustFilter uint32
	FilterIndex   uint32
	File          *uint16
	MaxFile       uint32
	FileTitle     *uint16
	MaxFileTitle  uint32
	InitialDir    *uint16
	Title         *uint16
	Flags         uint32
	FileOffset    uint16
	FileExtension uint16
	DefExt        *uint16
	CustData      uintptr
	Hook          uintptr
	TemplateName  *uint16
	Reserved      uintptr
	Reserved2     uint32
	FlagsEx       uint32
}

// PickFile shows the Open dialog. filter is pairs like "Keys (*.key)", "*.key".
func PickFile(owner HWND, title string, filter ...string) (string, bool) {
	var f []uint16
	for _, s := range filter {
		u, _ := syscall.UTF16FromString(s)
		f = append(f, u...)
	}
	f = append(f, 0)
	buf := make([]uint16, 1024)
	o := openFileName{Owner: owner, Filter: &f[0], File: &buf[0], MaxFile: uint32(len(buf)), Title: U16(title),
		Flags: 0x00001000 | 0x00000800 | 0x00000008} // FILEMUSTEXIST | PATHMUSTEXIST | NOCHANGEDIR
	o.Size = uint32(unsafe.Sizeof(o))
	if r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&o))); r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

type browseInfo struct {
	Owner       uintptr
	Root        uintptr
	DisplayName *uint16
	Title       *uint16
	Flags       uint32
	Callback    uintptr
	LParam      uintptr
	Image       int32
}

// PickFolder shows the folder picker.
func PickFolder(owner HWND, title string) (string, bool) {
	name := make([]uint16, 260)
	bi := browseInfo{Owner: owner, DisplayName: &name[0], Title: U16(title), Flags: 0x1 | 0x40} // RETURNONLYFSDIRS | NEWDIALOGSTYLE
	pidl, _, _ := pSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return "", false
	}
	defer pCoTaskMemFree.Call(pidl)
	path := make([]uint16, 32768)
	if r, _, _ := pSHGetPathFromIDW.Call(pidl, uintptr(unsafe.Pointer(&path[0]))); r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(path), true
}
