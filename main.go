package main

import (
	"os"
	"os/signal"
	"syscall"
	"unsafe"

	"github.com/getlantern/systray"
)

// version 由 build.ps1 通过 -ldflags "-X main.version=..." 注入
var version = "dev"

var mouseController *MouseController
var keyboardHook uintptr
var singleInstanceMutex uintptr

// 内部处理：接收已转换的指针，避免在处理逻辑中做 uintptr->unsafe.Pointer 的转换
func keyboardProcInternal(nCode int, wParam uintptr, lParam unsafe.Pointer) uintptr {
	if nCode >= 0 {
		kbStruct := (*KBDLLHOOKSTRUCT)(lParam)
		vkCode := kbStruct.VkCode
		var handled bool
		switch wParam {
		case WM_KEYDOWN, WM_SYSKEYDOWN:
			handled = mouseController.HandleKeyDown(vkCode)
		case WM_KEYUP, WM_SYSKEYUP:
			handled = mouseController.HandleKeyUp(vkCode)
		}
		if handled {
			return 1
		}
	}
	// 调用 CallNextHookEx 时需要 uintptr 参数，转换回去
	ret, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, uintptr(lParam))
	return ret
}

// acquireSingleInstance 通过命名互斥体保证单实例，已运行时返回 false。
func acquireSingleInstance() bool {
	name, _ := syscall.UTF16PtrFromString("Local\\mlite_single_instance")
	h, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		logger.Println("warning: 无法创建单实例互斥体，继续启动")
		return true
	}
	if err == syscall.Errno(ERROR_ALREADY_EXISTS) {
		procCloseHandle.Call(h)
		return false
	}
	singleInstanceMutex = h
	return true
}

func releaseSingleInstance() {
	if singleInstanceMutex != 0 {
		procCloseHandle.Call(singleInstanceMutex)
		singleInstanceMutex = 0
	}
}

func notifyAlreadyRunning() {
	title, _ := syscall.UTF16PtrFromString("mlite")
	msg, _ := syscall.UTF16PtrFromString("mlite 已经在运行中。\n请查看系统托盘图标。")
	procMessageBoxW.Call(0,
		uintptr(unsafe.Pointer(msg)),
		uintptr(unsafe.Pointer(title)),
		MB_OK|MB_ICONWARNING|MB_TOPMOST)
}

func main() {
	initLogging()
	logger.Printf("mlite %s 启动", version)

	if !acquireSingleInstance() {
		notifyAlreadyRunning()
		return
	}
	defer releaseSingleInstance()

	if procSetProcessDPIAware != nil {
		procSetProcessDPIAware.Call()
	}
	loadConfig()

	mouseController = NewMouseController()

	// 配置文件热重载（2 秒轮询，变化自动生效）
	startConfigWatch(mouseController)

	// 启动鼠标控制器
	go mouseController.Start()

	// 设置键盘钩子
	hookProc := syscall.NewCallback(func(nCode int, wParam uintptr, lParam unsafe.Pointer) uintptr {
		return keyboardProcInternal(nCode, wParam, lParam)
	})

	keyboardHook, _, _ = procSetWindowsHookEx.Call(WH_KEYBOARD_LL, hookProc, 0, 0)
	if keyboardHook == 0 {
		logger.Println("error: 键盘钩子安装失败")
		return
	}
	logger.Println("键盘钩子已安装")

	// 处理系统信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		mouseController.cleanup()
		procUnhookWindowsHookEx.Call(keyboardHook)
		systray.Quit()
	}()

	// 使用 systray 库运行托盘图标（会接管消息循环）
	systray.Run(onSystrayReady, func() {
		mouseController.cleanup()
		procUnhookWindowsHookEx.Call(keyboardHook)
	})
}
