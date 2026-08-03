package main

import (
	"math"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// keyBinding 描述一个键按下/松开时的动作；down/up 返回 true 表示该键已被消费。
type keyBinding struct {
	down func() bool
	up   func() bool
}

type MouseController struct {
	mu sync.Mutex

	enabled          bool
	locked           bool
	screenSelectMode bool

	movingUp    bool
	movingDown  bool
	movingLeft  bool
	movingRight bool

	slowMode bool
	fastMode bool

	wheelUp    bool
	wheelDown  bool
	wheelLeft  bool
	wheelRight bool

	leftToggled  bool
	rightToggled bool
	altPressed   bool
	ctrlPressed  bool
	winPressed   bool

	normalVelocity float64
	slowVelocity   float64
	fastVelocity   float64
	wheelVelocity  float64

	// 加速度：按住方向键时 currentVelocity 平滑逼近目标速度
	currentVelocity float64
	// 速度档位：0=慢速 1=中速 2=快速（默认中速）
	speedLevel int
	wrapAround bool // 屏幕边缘回绕

	keys           map[uint32]keyBinding
	cursorModified bool // 是否已经修改了系统光标（用于恢复）

	monitors []RECT
	stopCh   chan struct{}
}

func isShortcutModifierKey(vkCode uint32) bool {
	switch vkCode {
	case VK_LALT, VK_RALT, VK_LCONTROL, VK_RCONTROL, VK_LWIN, VK_RWIN:
		return true
	default:
		return false
	}
}

func (mc *MouseController) updateShortcutModifier(vkCode uint32, down bool) {
	switch vkCode {
	case VK_LALT, VK_RALT:
		mc.altPressed = down
	case VK_LCONTROL, VK_RCONTROL:
		mc.ctrlPressed = down
	case VK_LWIN, VK_RWIN:
		mc.winPressed = down
	}
}

func (mc *MouseController) shouldPassThroughShortcut(vkCode uint32) bool {
	_ = vkCode
	return mc.ctrlPressed || mc.winPressed || mc.altPressed
}

func NewMouseController() *MouseController {
	mc := &MouseController{
		normalVelocity: 1800,
		slowVelocity:   400,
		fastVelocity:   4000,
		wheelVelocity:  1200,
		speedLevel:     1, // 默认中速
		wrapAround:     true,
		stopCh:         make(chan struct{}),
	}

	mc.applyConfig()
	mc.enumMonitors()
	return mc
}

// applyConfig 从 config 全局应用速度/回绕/键位配置并重建按键表。
// 调用方需保证不会与其它 goroutine 对 keyXxx 全局的读取并发（内部用 mc.mu 保护）。
func (mc *MouseController) applyConfig() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	applyAllKeyConfig()

	if config.Speed.NormalVelocity > 0 {
		mc.normalVelocity = config.Speed.NormalVelocity
	}
	if config.Speed.SlowVelocity > 0 {
		mc.slowVelocity = config.Speed.SlowVelocity
	}
	if config.Speed.FastVelocity > 0 {
		mc.fastVelocity = config.Speed.FastVelocity
	}
	if config.Speed.WheelSpeed > 0 {
		mc.wheelVelocity = config.Speed.WheelSpeed
	}

	mc.wrapAround = true
	if config.WrapAround != nil {
		mc.wrapAround = *config.WrapAround
	}

	mc.keys = mc.buildKeyTable()
}

// buildKeyTable 根据当前配置的键位构建按键动作表（表驱动）。
func (mc *MouseController) buildKeyTable() map[uint32]keyBinding {
	t := make(map[uint32]keyBinding, 24)
	bind := func(vk uint32, down, up func() bool) {
		if vk != 0 {
			t[vk] = keyBinding{down: down, up: up}
		}
	}

	// 慢速 / 快速模式
	bind(keySlowModifier,
		func() bool { mc.slowMode = true; return true },
		func() bool { mc.slowMode = false; return true })
	bind(keyFastModifier,
		func() bool { mc.fastMode = true; return true },
		func() bool { mc.fastMode = false; return true })
	// README 约定 V 或 B 均为快速模式
	if keyFastModifier != VK_B {
		bind(VK_B,
			func() bool { mc.fastMode = true; return true },
			func() bool { mc.fastMode = false; return true })
	}

	// 速度档位循环：中速 → 快速 → 慢速 → 中速
	bind(keySpeedCycle,
		func() bool {
			mc.cycleSpeed()
			return true
		}, nil)

	// 移动
	bind(keyUp,
		func() bool { mc.movingUp = true; return true },
		func() bool { mc.movingUp = false; return true })
	bind(keyDown,
		func() bool { mc.movingDown = true; return true },
		func() bool { mc.movingDown = false; return true })
	bind(keyLeft,
		func() bool { mc.movingLeft = true; return true },
		func() bool { mc.movingLeft = false; return true })
	bind(keyRight,
		func() bool { mc.movingRight = true; return true },
		func() bool { mc.movingRight = false; return true })

	// 点击（按下/松开对应 down/up，支持拖拽）
	bind(keyLeftClick,
		func() bool { mc.mouseDown(MOUSEEVENTF_LEFTDOWN); return true },
		func() bool { mc.mouseUp(MOUSEEVENTF_LEFTUP); return true })
	bind(keyRightClick,
		func() bool { mc.mouseDown(MOUSEEVENTF_RIGHTDOWN); return true },
		func() bool { mc.mouseUp(MOUSEEVENTF_RIGHTUP); return true })
	bind(keyMiddleClick,
		func() bool { mc.mouseDown(MOUSEEVENTF_MIDDLEDOWN); return true },
		func() bool { mc.mouseUp(MOUSEEVENTF_MIDDLEUP); return true })

	// 按住切换
	bind(keyToggleLeft,
		func() bool {
			if mc.leftToggled {
				mc.mouseUp(MOUSEEVENTF_LEFTUP)
				mc.leftToggled = false
			} else {
				mc.mouseDown(MOUSEEVENTF_LEFTDOWN)
				mc.leftToggled = true
			}
			return true
		}, nil)
	bind(keyToggleRight,
		func() bool {
			if mc.rightToggled {
				mc.mouseUp(MOUSEEVENTF_RIGHTUP)
				mc.rightToggled = false
			} else {
				mc.mouseDown(MOUSEEVENTF_RIGHTDOWN)
				mc.rightToggled = true
			}
			return true
		}, nil)

	// 滚轮
	bind(keyWheelUp,
		func() bool { mc.wheelUp = true; return true },
		func() bool { mc.wheelUp = false; return true })
	bind(keyWheelDown,
		func() bool { mc.wheelDown = true; return true },
		func() bool { mc.wheelDown = false; return true })
	bind(keyWheelLeft,
		func() bool { mc.wheelLeft = true; return true },
		func() bool { mc.wheelLeft = false; return true })
	bind(keyWheelRight,
		func() bool { mc.wheelRight = true; return true },
		func() bool { mc.wheelRight = false; return true })

	// 禁用鼠标控制（README：Q 或 P）
	disableFn := func() bool {
		mc.enabled = false
		mc.reset()
		mc.requestStateApply()
		return true
	}
	bind(keyQuit, disableFn, nil)
	if keyQuit != VK_P {
		bind(VK_P, disableFn, nil)
	}

	// 左键点击并退出
	bind(keyClickAndQuit,
		func() bool {
			mc.mouseDown(MOUSEEVENTF_LEFTDOWN)
			mc.mouseUp(MOUSEEVENTF_LEFTUP)
			mc.enabled = false
			mc.reset()
			mc.requestStateApply()
			return true
		}, nil)

	return t
}

func (mc *MouseController) enumMonitors() {
	mc.monitors = nil
	callback := syscall.NewCallback(func(hMonitor, hdcMonitor, lprcMonitor, dwData uintptr) uintptr {
		var mi MONITORINFO
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		procGetMonitorInfo.Call(hMonitor, uintptr(unsafe.Pointer(&mi)))
		mc.monitors = append(mc.monitors, mi.RcMonitor)
		return 1
	})
	procEnumDisplayMonitors.Call(0, 0, callback, 0)
}

func (mc *MouseController) getMousePos() (int32, int32) {
	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y
}

func (mc *MouseController) setMousePos(x, y int32) {
	procSetCursorPos.Call(uintptr(x), uintptr(y))
}

func (mc *MouseController) mouseDown(flag uint32) {
	sendMouseInput(flag, 0)
}

func (mc *MouseController) mouseUp(flag uint32) {
	sendMouseInput(flag, 0)
}

func (mc *MouseController) mouseWheel(delta int32, horizontal bool) {
	if horizontal {
		sendMouseInput(MOUSEEVENTF_HWHEEL, uint32(delta))
	} else {
		sendMouseInput(MOUSEEVENTF_WHEEL, uint32(delta))
	}
}

func (mc *MouseController) getCurrentMonitorIndex() int {
	x, y := mc.getMousePos()
	for i, mon := range mc.monitors {
		if x >= mon.Left && x < mon.Right && y >= mon.Top && y < mon.Bottom {
			return i
		}
	}
	return 0
}

func (mc *MouseController) moveToMonitor(index int) {
	if index < 0 || index >= len(mc.monitors) {
		return
	}
	mon := mc.monitors[index]
	centerX := (mon.Left + mon.Right) / 2
	centerY := (mon.Top + mon.Bottom) / 2
	mc.setMousePos(centerX, centerY)
}

func (mc *MouseController) nextMonitor() {
	mc.enumMonitors() // 支持显示器热插拔后即时刷新
	if len(mc.monitors) <= 1 {
		return
	}
	current := mc.getCurrentMonitorIndex()
	next := (current + 1) % len(mc.monitors)
	mc.moveToMonitor(next)
}

func (mc *MouseController) prevMonitor() {
	mc.enumMonitors() // 支持显示器热插拔后即时刷新
	if len(mc.monitors) <= 1 {
		return
	}
	current := mc.getCurrentMonitorIndex()
	prev := (current - 1 + len(mc.monitors)) % len(mc.monitors)
	mc.moveToMonitor(prev)
}

func (mc *MouseController) getEffectiveVelocity() float64 {
	if mc.slowMode {
		return mc.slowVelocity
	}
	if mc.fastMode {
		return mc.fastVelocity
	}
	switch mc.speedLevel {
	case 0:
		return mc.slowVelocity
	case 2:
		return mc.fastVelocity
	default:
		return mc.normalVelocity
	}
}

// cycleSpeed 在慢速/中速/快速三档间循环，并刷新托盘提示。
func (mc *MouseController) cycleSpeed() {
	mc.speedLevel = (mc.speedLevel + 1) % 3
	mc.requestStateApply()
}

func (mc *MouseController) Start() {
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()

	last := time.Now()
	for {
		select {
		case <-mc.stopCh:
			return
		case now := <-ticker.C:
			delta := now.Sub(last).Seconds()
			last = now
			// 系统休眠/卡顿后可能出现大的间隔，限制最大步长防止光标跳变
			if delta > 0.05 {
				delta = 0.05
			}
			mc.update(delta)
		}
	}
}

func (mc *MouseController) update(delta float64) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if !mc.enabled {
		return
	}

	// 目标速度：仅按住方向键时才有移动速度，否则为 0（用于平滑减速）
	moving := mc.movingUp || mc.movingDown || mc.movingLeft || mc.movingRight
	target := 0.0
	if moving {
		target = mc.getEffectiveVelocity()
	}
	// 平滑加速/减速（指数逼近；加速慢、减速快，手感更跟手）
	tau := 0.12
	if target < mc.currentVelocity {
		tau = 0.06
	}
	mc.currentVelocity += (target - mc.currentVelocity) * (1 - math.Exp(-delta/tau))
	if math.Abs(mc.currentVelocity) < 1 {
		mc.currentVelocity = 0
	}

	velX := 0.0
	velY := 0.0
	if mc.movingUp {
		velY = -mc.currentVelocity
	}
	if mc.movingDown {
		velY = mc.currentVelocity
	}
	if mc.movingLeft {
		velX = -mc.currentVelocity
	}
	if mc.movingRight {
		velX = mc.currentVelocity
	}

	if velX != 0 && velY != 0 {
		velX *= 0.707
		velY *= 0.707
	}

	if velX != 0 || velY != 0 {
		x, y := mc.getMousePos()
		newX := x + int32(velX*delta)
		newY := y + int32(velY*delta)
		if mc.wrapAround {
			newX, newY = mc.wrapCoordinates(newX, newY)
		}
		mc.setMousePos(newX, newY)
	}

	wheelDelta := mc.wheelDeltaFor(delta)

	if mc.wheelUp {
		mc.mouseWheel(wheelDelta, false)
	}
	if mc.wheelDown {
		mc.mouseWheel(-wheelDelta, false)
	}
	if mc.wheelLeft {
		mc.mouseWheel(-wheelDelta, true)
	}
	if mc.wheelRight {
		mc.mouseWheel(wheelDelta, true)
	}
}

// wheelDeltaFor 根据当前模式计算单帧滚轮增量：
// 慢速（Shift）→ 固定 200；快速（V/B）→ fastVelocity；默认 wheelVelocity。
func (mc *MouseController) wheelDeltaFor(delta float64) int32 {
	switch {
	case mc.slowMode:
		return int32(200 * delta)
	case mc.fastMode:
		return int32(mc.fastVelocity * delta)
	default:
		return int32(mc.wheelVelocity * delta)
	}
}

// virtualScreenBounds 返回虚拟桌面（所有显示器的并集）的边界。
func virtualScreenBounds() (left, top, width, height int32) {
	x, _, _ := procGetSystemMetrics.Call(SM_XVIRTUALSCREEN)
	left = int32(x)
	y, _, _ := procGetSystemMetrics.Call(SM_YVIRTUALSCREEN)
	top = int32(y)
	w, _, _ := procGetSystemMetrics.Call(SM_CXVIRTUALSCREEN)
	width = int32(w)
	h, _, _ := procGetSystemMetrics.Call(SM_CYVIRTUALSCREEN)
	height = int32(h)
	return
}

// wrapRect 在给定矩形内做回绕（越界跳到对侧），供屏幕边缘回绕使用。
func wrapRect(x, y, l, t, w, h int32) (int32, int32) {
	if w <= 0 || h <= 0 {
		return x, y
	}
	if x < l {
		x = l + w - 1
	} else if x >= l+w {
		x = l
	}
	if y < t {
		y = t + h - 1
	} else if y >= t+h {
		y = t
	}
	return x, y
}

// wrapCoordinates 把坐标回绕到虚拟屏幕范围内（屏幕边缘回绕）。
func (mc *MouseController) wrapCoordinates(x, y int32) (int32, int32) {
	l, t, w, h := virtualScreenBounds()
	return wrapRect(x, y, l, t, w, h)
}

func (mc *MouseController) HandleKeyDown(vkCode uint32) bool {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.updateShortcutModifier(vkCode, true)

	if mc.locked {
		return false
	}

	if mc.altPressed && (vkCode == keyEnable || vkCode == VK_CAPSLOCK) {
		mc.enabled = !mc.enabled
		if !mc.enabled {
			mc.reset()
		}
		// 光标/托盘等重活在后台线程异步应用，避免阻塞键盘钩子回调
		mc.requestStateApply()
		return true
	}

	if !mc.enabled {
		return false
	}

	if mc.shouldPassThroughShortcut(vkCode) {
		return false
	}

	if vkCode == keyScreenSelect {
		mc.screenSelectMode = !mc.screenSelectMode
		if mc.screenSelectMode {
			mc.enumMonitors() // 进入时刷新显示器列表（支持热插拔）
		}
		return true
	}

	if mc.screenSelectMode {
		if vkCode == keyLeft {
			mc.prevMonitor()
		} else if vkCode == keyRight {
			mc.nextMonitor()
		}
		return true
	}

	if b, ok := mc.keys[vkCode]; ok && b.down != nil {
		return b.down()
	}
	return false
}

func (mc *MouseController) HandleKeyUp(vkCode uint32) bool {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	wasShortcutModifier := isShortcutModifierKey(vkCode)
	mc.updateShortcutModifier(vkCode, false)

	if !mc.enabled {
		return false
	}

	if wasShortcutModifier || mc.shouldPassThroughShortcut(vkCode) {
		return false
	}

	if b, ok := mc.keys[vkCode]; ok && b.up != nil {
		return b.up()
	}
	return false
}

func (mc *MouseController) reset() {
	mc.movingUp = false
	mc.movingDown = false
	mc.movingLeft = false
	mc.movingRight = false
	mc.slowMode = false
	mc.fastMode = false
	mc.wheelUp = false
	mc.wheelDown = false
	mc.wheelLeft = false
	mc.wheelRight = false
	mc.screenSelectMode = false
	mc.altPressed = false
	mc.ctrlPressed = false
	mc.winPressed = false
	mc.currentVelocity = 0
	if mc.leftToggled {
		mc.mouseUp(MOUSEEVENTF_LEFTUP)
		mc.leftToggled = false
	}
	if mc.rightToggled {
		mc.mouseUp(MOUSEEVENTF_RIGHTUP)
		mc.rightToggled = false
	}
}

func (mc *MouseController) Stop() {
	close(mc.stopCh)
}

func (mc *MouseController) setCursorEnabled() {
	exeDir := filepath.Dir(os.Args[0])
	cursorDir := config.CurorStylePath
	if cursorDir == "" {
		cursorDir = filepath.Join(exeDir, "assets", "Normal")
	} else if !filepath.IsAbs(cursorDir) {
		cursorDir = filepath.Join(exeDir, cursorDir)
	}

	// Normal 目录下的高分辨率光标映射
	mapFiles := map[string]uintptr{
		"Normal.cur":            uintptr(OCR_NORMAL),      // 箭头
		"Text.cur":              uintptr(OCR_IBEAM),       // 文本光标
		"Busy.ani":              uintptr(OCR_WAIT),        // 等待
		"Precision.cur":         uintptr(OCR_CROSS),       // 十字/精确选择
		"Move.cur":              uintptr(OCR_SIZEALL),     // 移动
		"Diagonal Resize 1.cur": uintptr(OCR_SIZENWSE),    // 对角线调整 \
		"Diagonal Resize 2.cur": uintptr(OCR_SIZENESW),    // 对角线调整 /
		"Horizontal Resize.cur": uintptr(OCR_SIZEWE),      // 水平调整
		"Vertical Resize.cur":   uintptr(OCR_SIZENS),      // 垂直调整
		"Link.cur":              uintptr(OCR_HAND),        // 手形/链接
		"Help.cur":              uintptr(OCR_HELP),        // 帮助
		"Working.ani":           uintptr(OCR_APPSTARTING), // 后台工作中
		"Unavailable.cur":       uintptr(OCR_NO),          // 禁止
	}

	for fname, target := range mapFiles {
		curPath := filepath.Join(cursorDir, fname)
		if ptr, err := syscall.UTF16PtrFromString(curPath); err == nil {
			hcur, _, _ := procLoadCursorFromFile.Call(uintptr(unsafe.Pointer(ptr)))
			if hcur != 0 {
				copied, _, _ := procCopyIcon.Call(hcur)
				if copied != 0 {
					procSetSystemCursor.Call(copied, target)
				}
				// SetSystemCursor 会销毁传入的副本(copied)，但 LoadCursorFromFile
				// 返回的原始句柄需要自行销毁，否则每次启用都会泄漏 GDI 句柄
				procDestroyCursor.Call(hcur)
			}
		}
	}

	mc.mu.Lock()
	mc.cursorModified = true
	mc.mu.Unlock()
}

func (mc *MouseController) restoreCursor() {
	procSystemParametersInfo.Call(SPI_SETCURSORS, 0, 0, 0)
	mc.mu.Lock()
	mc.cursorModified = false
	mc.mu.Unlock()
}

func (mc *MouseController) cleanup() {
	mc.mu.Lock()
	modified := mc.cursorModified
	mc.mu.Unlock()
	if modified {
		mc.restoreCursor()
	}
	mc.Stop()
}

// requestStateApply 将“应用当前状态（光标+托盘）”投递到托盘 goroutine 执行，
// 使键盘钩子回调能够立即返回，避免阻塞系统输入。
func (mc *MouseController) requestStateApply() {
	requestTray(mc.applyState)
}

// applyState 必须在托盘 goroutine 上执行（保证 systray API 线程安全），
// 读取当前状态并同步系统光标与托盘图标。
func (mc *MouseController) applyState() {
	mc.mu.Lock()
	enabled := mc.enabled
	locked := mc.locked
	modified := mc.cursorModified
	level := mc.speedLevel
	mc.mu.Unlock()

	switch {
	case locked, !enabled:
		if modified {
			mc.restoreCursor()
		}
	case enabled:
		mc.setCursorEnabled()
	}
	updateSystrayState(enabled, locked, level)
}

func (mc *MouseController) toggleEnabled() {
	mc.mu.Lock()
	if !mc.locked {
		mc.enabled = !mc.enabled
		if !mc.enabled {
			mc.reset()
		}
	}
	mc.mu.Unlock()
	mc.applyState() // 由菜单点击回调调用，已位于托盘 goroutine
}

func (mc *MouseController) toggleLock() {
	mc.mu.Lock()
	if mc.locked {
		mc.locked = false
	} else {
		mc.locked = true
		if mc.enabled {
			mc.enabled = false
			mc.reset()
		}
	}
	mc.mu.Unlock()
	mc.applyState()
}
