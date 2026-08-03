package main

import (
	"os"
	"syscall"
	"unsafe"
)

// 开机自启动：通过注册表 HKCU\...\Run 键实现（无需管理员权限）。

const (
	runKeyPath   = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValueName = "mlite"
)

// isAutoStartEnabled 查询 Run 键中是否存在 mlite 的启动项。
func isAutoStartEnabled() bool {
	var hKey uintptr
	path, _ := syscall.UTF16PtrFromString(runKeyPath)
	ret, _, _ := procRegOpenKeyExW.Call(
		HKEY_CURRENT_USER,
		uintptr(unsafe.Pointer(path)),
		0, // reserved
		KEY_QUERY_VALUE,
		uintptr(unsafe.Pointer(&hKey)),
	)
	if ret != 0 {
		return false
	}
	defer procRegCloseKey.Call(hKey)

	var dataType uint32
	var dataLen uint32
	name, _ := syscall.UTF16PtrFromString(runValueName)
	ret, _, _ = procRegQueryValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(name)),
		0, 0, // reserved / lpType
		0, // lpData = NULL，先查询
		uintptr(unsafe.Pointer(&dataLen)),
	)
	_ = dataType
	return ret == 0 // 查询成功即表示值存在
}

// setAutoStart 开启或关闭开机自启动。
func setAutoStart(enabled bool) error {
	if enabled {
		return enableAutoStart()
	}
	return disableAutoStart()
}

func enableAutoStart() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// 路径用引号包裹，避免包含空格时启动失败
	value := `"` + exe + `"`

	hKey, err := openRunKey(KEY_SET_VALUE)
	if err != nil {
		return err
	}
	defer procRegCloseKey.Call(hKey)

	name, _ := syscall.UTF16PtrFromString(runValueName)
	valuePtr, _ := syscall.UTF16PtrFromString(value)
	ret, _, _ := procRegSetValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(name)),
		0, // reserved
		REG_SZ,
		uintptr(unsafe.Pointer(valuePtr)),
		uintptr((len(value)+1)*2), // 含结尾 null 的字节数
	)
	if ret != 0 {
		return syscall.Errno(ret)
	}
	return nil
}

func disableAutoStart() error {
	hKey, err := openRunKey(KEY_SET_VALUE)
	if err != nil {
		return err
	}
	defer procRegCloseKey.Call(hKey)

	name, _ := syscall.UTF16PtrFromString(runValueName)
	ret, _, _ := procRegDeleteValueW.Call(hKey, uintptr(unsafe.Pointer(name)))
	if ret != 0 && syscall.Errno(ret) != ERROR_FILE_NOT_FOUND {
		return syscall.Errno(ret)
	}
	return nil
}

// openRunKey 打开 Run 注册表键，返回句柄；调用方负责 RegCloseKey。
func openRunKey(samDesired uint32) (uintptr, error) {
	var hKey uintptr
	path, _ := syscall.UTF16PtrFromString(runKeyPath)
	ret, _, _ := procRegOpenKeyExW.Call(
		HKEY_CURRENT_USER,
		uintptr(unsafe.Pointer(path)),
		0, // reserved
		uintptr(samDesired),
		uintptr(unsafe.Pointer(&hKey)),
	)
	if ret != 0 {
		return 0, syscall.Errno(ret)
	}
	return hKey, nil
}

// toggleAutoStart 切换开机自启动状态并刷新菜单勾选（在托盘 goroutine 上调用）。
func toggleAutoStart() {
	now := isAutoStartEnabled()
	if err := setAutoStart(!now); err != nil {
		logger.Printf("error: 切换开机自启动失败: %v", err)
		return
	}
	if !now {
		logger.Printf("已开启开机自启动: %s", runValueName)
		mAutoStart.Check()
	} else {
		logger.Println("已关闭开机自启动")
		mAutoStart.Uncheck()
	}
}
