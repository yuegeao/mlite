package main

import (
    "syscall"
    "unsafe"
)

var trayHwnd uintptr

func createHiddenWindow() uintptr {
    hInstance, _, _ := procGetModuleHandle.Call(0)

    className, _ := syscall.UTF16PtrFromString("MouseMasterLiteTray")

    wndProc := syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
        switch msg {
        case WM_TRAYICON:
            switch lParam {
            case WM_RBUTTONUP:
                showTrayMenu(hwnd)
                return 0
            case WM_LBUTTONUP:
                mouseController.toggleEnabled()
                return 0
            }
        case WM_COMMAND:
            menuID := int(wParam & 0xFFFF)
            switch menuID {
            case ID_TOGGLE:
                mouseController.toggleEnabled()
            case ID_EXIT:
                mouseController.cleanup()
                procPostQuitMessage.Call(0)
            }
            return 0
        }
        ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
        return ret
    })

    var wcex WNDCLASSEX
    wcex.CbSize = uint32(unsafe.Sizeof(wcex))
    wcex.LpfnWndProc = wndProc
    wcex.HInstance = hInstance
    wcex.LpszClassName = className

    procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wcex)))

    hwnd, _, _ := procCreateWindowEx.Call(
        0,
        uintptr(unsafe.Pointer(className)),
        0,
        0,
        0, 0, 0, 0,
        0, 0,
        hInstance,
        0,
    )
    return hwnd
}

func showTrayMenu(hwnd uintptr) {
    menu, _, _ := procCreatePopupMenu.Call()
    if menu == 0 {
        return
    }

    var toggleText *uint16
    if mouseController.enabled {
        toggleText, _ = syscall.UTF16PtrFromString("禁用 (&D)")
    } else {
        toggleText, _ = syscall.UTF16PtrFromString("启用 (&E)")
    }
    exitText, _ := syscall.UTF16PtrFromString("退出 (&X)")

    procAppendMenu.Call(menu, MF_STRING, ID_TOGGLE, uintptr(unsafe.Pointer(toggleText)))
    procAppendMenu.Call(menu, MF_SEPARATOR, 0, 0)
    procAppendMenu.Call(menu, MF_STRING, ID_EXIT, uintptr(unsafe.Pointer(exitText)))

    var pt POINT
    procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))

    procSetForegroundWindow.Call(hwnd)
    procTrackPopupMenu.Call(menu, TPM_LEFTALIGN|TPM_BOTTOMALIGN|TPM_RIGHTBUTTON, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
    procPostMessage.Call(hwnd, 0x0000 /* WM_NULL */, 0, 0)
    procDestroyMenu.Call(menu)
}

func (mc *MouseController) initTrayIcon() {
    trayHwnd = createHiddenWindow()
    if trayHwnd == 0 {
        return
    }

    shell32Path, _ := syscall.UTF16PtrFromString("shell32.dll")
    mc.trayIconDisabled, _, _ = procExtractIcon.Call(
        0, uintptr(unsafe.Pointer(shell32Path)), 1)
    mc.trayIconEnabled, _, _ = procExtractIcon.Call(
        0, uintptr(unsafe.Pointer(shell32Path)), 44)

    mc.trayData.CbSize = uint32(unsafe.Sizeof(mc.trayData))
    mc.trayData.HWnd = trayHwnd
    mc.trayData.UID = 1
    mc.trayData.UFlags = NIF_ICON | NIF_TIP | NIF_MESSAGE
    mc.trayData.UCallbackMessage = WM_TRAYICON
    mc.trayData.HIcon = mc.trayIconDisabled

    tip := "MouseMaster Lite - 已禁用 (右键菜单)"
    for i, r := range tip {
        if i >= 127 {
            break
        }
        mc.trayData.SzTip[i] = uint16(r)
    }

    procShell_NotifyIcon.Call(NIM_ADD, uintptr(unsafe.Pointer(&mc.trayData)))
}

func (mc *MouseController) updateTrayIcon() {
    if mc.enabled {
        mc.trayData.HIcon = mc.trayIconEnabled
        tip := "MouseMaster Lite - 已启用 ✓"
        for i := range mc.trayData.SzTip {
            mc.trayData.SzTip[i] = 0
        }
        for i, r := range tip {
            if i >= 127 {
                break
            }
            mc.trayData.SzTip[i] = uint16(r)
        }
    } else {
        mc.trayData.HIcon = mc.trayIconDisabled
        tip := "MouseMaster Lite - 已禁用"
        for i := range mc.trayData.SzTip {
            mc.trayData.SzTip[i] = 0
        }
        for i, r := range tip {
            if i >= 127 {
                break
            }
            mc.trayData.SzTip[i] = uint16(r)
        }
    }
    procShell_NotifyIcon.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&mc.trayData)))
}

func (mc *MouseController) removeTrayIcon() {
    procShell_NotifyIcon.Call(NIM_DELETE, uintptr(unsafe.Pointer(&mc.trayData)))
}