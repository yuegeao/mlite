package main

import (
	"syscall"
	"unsafe"
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	procSetWindowsHookEx     = user32.NewProc("SetWindowsHookExW")
	procCallNextHookEx       = user32.NewProc("CallNextHookEx")
	procSetProcessDPIAware   = user32.NewProc("SetProcessDPIAware")
	procUnhookWindowsHookEx  = user32.NewProc("UnhookWindowsHookEx")
	procGetCursorPos         = user32.NewProc("GetCursorPos")
	procSetCursorPos         = user32.NewProc("SetCursorPos")
	procSendInput            = user32.NewProc("SendInput")
	procEnumDisplayMonitors  = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfo       = user32.NewProc("GetMonitorInfoW")
	procGetSystemMetrics     = user32.NewProc("GetSystemMetrics")
	procSetSystemCursor      = user32.NewProc("SetSystemCursor")
	procCopyIcon             = user32.NewProc("CopyIcon")
	procDestroyCursor        = user32.NewProc("DestroyCursor")
	procLoadCursorFromFile   = user32.NewProc("LoadCursorFromFileW")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
	procMessageBoxW          = user32.NewProc("MessageBoxW")

	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutexW = kernel32.NewProc("CreateMutexW")
	procCloseHandle  = kernel32.NewProc("CloseHandle")

	advapi32             = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW    = advapi32.NewProc("RegOpenKeyExW")
	procRegSetValueExW   = advapi32.NewProc("RegSetValueExW")
	procRegQueryValueExW = advapi32.NewProc("RegQueryValueExW")
	procRegDeleteValueW  = advapi32.NewProc("RegDeleteValueW")
	procRegCloseKey      = advapi32.NewProc("RegCloseKey")
)

const (
	ERROR_ALREADY_EXISTS = 183

	MB_OK           = 0x00000000
	MB_ICONWARNING  = 0x00000030
	MB_ICONINFORMAT = 0x00000040
	MB_TOPMOST      = 0x00040000

	// 注册表（开机自启动）
	HKEY_CURRENT_USER    = 0x80000001
	KEY_QUERY_VALUE      = 0x0001
	KEY_SET_VALUE        = 0x0002
	REG_SZ               = 1
	ERROR_FILE_NOT_FOUND = 2
)

const (
	WH_KEYBOARD_LL = 13
	WM_KEYDOWN     = 0x0100
	WM_KEYUP       = 0x0101
	WM_SYSKEYDOWN  = 0x0104
	WM_SYSKEYUP    = 0x0105
	WM_COMMAND     = 0x0111
	WM_RBUTTONUP   = 0x0205
	WM_LBUTTONUP   = 0x0202

	WM_USER        = 0x0400
	WM_TRAYICON    = WM_USER + 1
	WM_CONTEXTMENU = 0x007B
	WM_NULL        = 0x0000

	// Menu / Tray
	MF_STRING       = 0x0000
	MF_SEPARATOR    = 0x0800
	TPM_BOTTOMALIGN = 0x0020
	TPM_LEFTALIGN   = 0x0000
	TPM_RIGHTBUTTON = 0x0002

	NIM_ADD    = 0x00000000
	NIM_MODIFY = 0x00000001
	NIM_DELETE = 0x00000002

	NIF_MESSAGE = 0x00000001
	NIF_ICON    = 0x00000002
	NIF_TIP     = 0x00000004
	NIF_INFO    = 0x00000010
	NIF_GUID    = 0x00000020
	NIF_SHOWTIP = 0x00000080

	// Shell_NotifyIcon version
	NOTIFYICON_VERSION   = 3
	NOTIFYICON_VERSION_4 = 4
	NIM_SETVERSION       = 0x00000004

	// Tray notification messages (Windows 11)
	NIN_SELECT          = 0x0400
	NIN_KEYSELECT       = 0x0401
	NINF_KEY            = 0x0001
	WM_CONTEXTMENU_TRAY = 0x007B

	// Mouse events（新增）
	MOUSEEVENTF_MOVE       = 0x0001
	MOUSEEVENTF_LEFTDOWN   = 0x0002
	MOUSEEVENTF_LEFTUP     = 0x0004
	MOUSEEVENTF_RIGHTDOWN  = 0x0008
	MOUSEEVENTF_RIGHTUP    = 0x0010
	MOUSEEVENTF_MIDDLEDOWN = 0x0020
	MOUSEEVENTF_MIDDLEUP   = 0x0040
	MOUSEEVENTF_WHEEL      = 0x0800
	MOUSEEVENTF_HWHEEL     = 0x01000
	MOUSEEVENTF_ABSOLUTE   = 0x8000

	// SendInput 的 INPUT.type
	INPUT_MOUSE = 0

	// Cursor IDs
	IDC_ARROW  = 32512
	IDC_CROSS  = 32515
	IDC_HAND   = 32649
	OCR_NORMAL = 32512

	// 常用 OCR
	OCR_IBEAM       = 32513
	OCR_WAIT        = 32514
	OCR_CROSS       = 32515
	OCR_UP          = 32516
	OCR_NO          = 32648
	OCR_SIZE        = 32640
	OCR_ICON        = 32641
	OCR_SIZENWSE    = 32642
	OCR_SIZENESW    = 32643
	OCR_SIZEWE      = 32644
	OCR_SIZENS      = 32645
	OCR_SIZEALL     = 32646
	OCR_HAND        = 32649
	OCR_APPSTARTING = 32650
	OCR_HELP        = 32651

	// Menu IDs
	ID_TOGGLE = 1001
	ID_EXIT   = 1002

	// SystemParametersInfo
	SPI_SETCURSORS = 0x0057

	// GetSystemMetrics - 虚拟屏幕（所有显示器并集）
	SM_XVIRTUALSCREEN  = 76
	SM_YVIRTUALSCREEN  = 77
	SM_CXVIRTUALSCREEN = 78
	SM_CYVIRTUALSCREEN = 79
)

type POINT struct {
	X, Y int32
}

type RECT struct {
	Left, Top, Right, Bottom int32
}

type MONITORINFO struct {
	CbSize    uint32
	RcMonitor RECT
	RcWork    RECT
	DwFlags   uint32
}

type KBDLLHOOKSTRUCT struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

// INPUT 用于 SendInput。Go 编译器会根据 MOUSEINPUT 的 uintptr 对齐自动填充：
// x64 下 sizeof(INPUT)=40，x86 下=28，与 C 布局一致。
type INPUT struct {
	Type uint32
	Mi   MOUSEINPUT
}

type MOUSEINPUT struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type NOTIFYICONDATA struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32 // NOTIFYICON_VERSION_4 for Windows 11
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

type WNDCLASSEX struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

// sendMouseInput 通过 SendInput 发送一次鼠标输入（替代已废弃的 mouse_event）。
// mouseData 用于滚轮（MOUSEEVENTF_WHEEL / HWHEEL），其他事件传 0。
func sendMouseInput(flags uint32, mouseData uint32) {
	var input INPUT
	input.Type = INPUT_MOUSE
	input.Mi.DwFlags = flags
	input.Mi.MouseData = mouseData
	procSendInput.Call(1, uintptr(unsafe.Pointer(&input)), unsafe.Sizeof(input))
}
