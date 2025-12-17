package main

import (
	"os"
	"os/signal"
	"syscall"
	"unsafe"
)

// ...existing code...
var mouseController *MouseController
var keyboardHook uintptr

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

func main() {

	if procSetProcessDPIAware != nil {
		procSetProcessDPIAware.Call()
	}
	loadConfig()

	mouseController = NewMouseController()

	mouseController.initTrayIcon()
	go mouseController.Start()

	hookProc := syscall.NewCallback(func(nCode int, wParam uintptr, lParam uintptr) uintptr {
		return keyboardProcInternal(nCode, wParam, unsafe.Pointer(lParam))
	})

	var err error
	keyboardHook, _, err = procSetWindowsHookEx.Call(WH_KEYBOARD_LL, hookProc, 0, 0)
	if keyboardHook == 0 {
		_ = err
		return
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		mouseController.cleanup()
		procUnhookWindowsHookEx.Call(keyboardHook)
		os.Exit(0)
	}()

	var msg MSG
	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}

	mouseController.cleanup()
	procUnhookWindowsHookEx.Call(keyboardHook)
}
