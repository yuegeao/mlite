package main

import (
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/getlantern/systray"
)

//go:embed assets/activated.ico
var iconEnabled []byte

//go:embed assets/unactivated.ico
var iconDisabled []byte

var mToggle *systray.MenuItem
var mLock *systray.MenuItem
var mQuit *systray.MenuItem
var mOpenConfig *systray.MenuItem
var mAutoStart *systray.MenuItem
var mReload *systray.MenuItem
var mAbout *systray.MenuItem

// trayCh 收集需要回到托盘 goroutine 执行的 UI 更新，保证 systray API 线程安全。
var trayCh = make(chan func(), 16)

// requestTray 非阻塞投递一个需要在托盘 goroutine 执行的任务。
func requestTray(fn func()) {
	select {
	case trayCh <- fn:
	default:
	}
}

// loadTrayIconsFromFile 允许用户用 exe 旁边的 assets/*.ico 覆盖内置图标。
func loadTrayIconsFromFile() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	exeDir := filepath.Dir(exe)

	readIcon := func(relPath string) []byte {
		paths := []string{
			filepath.Join(exeDir, relPath),
			relPath,
			filepath.Base(relPath),
		}
		for _, p := range paths {
			if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
				return data
			}
		}
		return nil
	}

	if data := readIcon(filepath.Join("assets", "activated.ico")); data != nil {
		iconEnabled = data
	}
	if data := readIcon(filepath.Join("assets", "unactivated.ico")); data != nil {
		iconDisabled = data
	}
}

func onSystrayReady() {
	loadTrayIconsFromFile()

	systray.SetTitle("mlite")
	systray.SetTooltip("mlite")

	mToggle = systray.AddMenuItem("启用 (&E)", "切换启用/禁用")
	mLock = systray.AddMenuItem("锁定", "锁定后激活热键无法启用")
	mOpenConfig = systray.AddMenuItem("打开热键配置文件", "打开config.json")
	mAutoStart = systray.AddMenuItemCheckbox("开机自启动", "登录 Windows 后自动运行", isAutoStartEnabled())
	mReload = systray.AddMenuItem("重启", "重新启动程序以加载最新config.json")
	systray.AddSeparator()
	mAbout = systray.AddMenuItem("关于", "版本信息")
	systray.AddSeparator()
	mQuit = systray.AddMenuItem("退出 (&X)", "退出程序")

	// 初始化托盘图标状态（禁用状态不会触碰系统光标）
	mouseController.applyState()

	go func() {
		for {
			select {
			case <-mToggle.ClickedCh:
				mouseController.toggleEnabled()
			case <-mLock.ClickedCh:
				mouseController.toggleLock()
			case <-mOpenConfig.ClickedCh:
				openConfigFile()
			case <-mAutoStart.ClickedCh:
				toggleAutoStart()
			case <-mReload.ClickedCh:
				restartWithConfigReload()
			case <-mAbout.ClickedCh:
				showAbout()
			case <-mQuit.ClickedCh:
				mouseController.cleanup()
				systray.Quit()
				return
			case fn := <-trayCh:
				fn()
			}
		}
	}()
}

// updateSystrayState 必须在托盘 goroutine 上调用。
func updateSystrayState(enabled, locked bool, speedLevel int) {
	if locked {
		systray.SetIcon(iconDisabled)
		systray.SetTooltip("mlite - 已锁定")
		mToggle.SetTitle("启用 (&E)")
		mToggle.Disable()
		mLock.SetTitle("解锁")
		return
	}

	mToggle.Enable()
	mLock.SetTitle("锁定")

	levelName := "中速"
	switch speedLevel {
	case 0:
		levelName = "慢速"
	case 2:
		levelName = "快速"
	}

	if enabled {
		systray.SetIcon(iconEnabled)
		systray.SetTooltip("mlite - 已启用 (" + levelName + ")")
		mToggle.SetTitle("禁用 (&D)")
	} else {
		systray.SetIcon(iconDisabled)
		systray.SetTooltip("mlite - 已禁用")
		mToggle.SetTitle("启用 (&E)")
	}
}

func showAbout() {
	title, _ := syscall.UTF16PtrFromString("关于 mlite")
	msg, _ := syscall.UTF16PtrFromString("mlite " + version + "\nWindows 键盘控制鼠标工具")
	procMessageBoxW.Call(0,
		uintptr(unsafe.Pointer(msg)),
		uintptr(unsafe.Pointer(title)),
		MB_OK|MB_ICONINFORMAT|MB_TOPMOST)
}

func openConfigFile() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Dir(exe)
	configPath := filepath.Join(dir, "config.json")
	exec.Command("rundll32", "url.dll,FileProtocolHandler", configPath).Start()
}

func restartWithConfigReload() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	// 启动新进程
	cmd := exec.Command(exe)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		return
	}
	// 清理并退出当前进程
	mouseController.cleanup()
	systray.Quit()
	os.Exit(0)
}
