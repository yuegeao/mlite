package main

import (
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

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

	monitors []RECT
	stopCh   chan struct{}
}

func isShortcutModifierKey(vkCode uint32) bool {
	switch vkCode {
	case VK_LALT, 0xA5, 0xA2, 0xA3, 0x5B, 0x5C:
		return true
	default:
		return false
	}
}

func (mc *MouseController) updateShortcutModifier(vkCode uint32, down bool) {
	switch vkCode {
	case VK_LALT, 0xA5:
		mc.altPressed = down
	case 0xA2, 0xA3:
		mc.ctrlPressed = down
	case 0x5B, 0x5C:
		mc.winPressed = down
	}
}

func (mc *MouseController) isControllerModifier(vkCode uint32) bool {
	return vkCode == keySlowModifier || vkCode == keyFastModifier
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
		stopCh:         make(chan struct{}),
	}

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

	mc.enumMonitors()
	return mc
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
	procMouseEvent.Call(uintptr(flag), 0, 0, 0, 0)
}

func (mc *MouseController) mouseUp(flag uint32) {
	procMouseEvent.Call(uintptr(flag), 0, 0, 0, 0)
}

func (mc *MouseController) mouseWheel(delta int32, horizontal bool) {
	if horizontal {
		procMouseEvent.Call(MOUSEEVENTF_HWHEEL, 0, 0, uintptr(delta), 0)
	} else {
		procMouseEvent.Call(MOUSEEVENTF_WHEEL, 0, 0, uintptr(delta), 0)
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
	if len(mc.monitors) <= 1 {
		return
	}
	current := mc.getCurrentMonitorIndex()
	next := (current + 1) % len(mc.monitors)
	mc.moveToMonitor(next)
}

func (mc *MouseController) prevMonitor() {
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
	return mc.normalVelocity
}

func (mc *MouseController) Start() {
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-mc.stopCh:
			return
		case <-ticker.C:
			mc.update(0.016)
		}
	}
}

func (mc *MouseController) update(delta float64) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if !mc.enabled {
		return
	}

	velocity := mc.getEffectiveVelocity()
	velX := 0.0
	velY := 0.0

	if mc.movingUp {
		velY = -velocity
	}
	if mc.movingDown {
		velY = velocity
	}
	if mc.movingLeft {
		velX = -velocity
	}
	if mc.movingRight {
		velX = velocity
	}

	if velX != 0 && velY != 0 {
		velX *= 0.707
		velY *= 0.707
	}

	if velX != 0 || velY != 0 {
		x, y := mc.getMousePos()
		newX := x + int32(velX*delta)
		newY := y + int32(velY*delta)
		mc.setMousePos(newX, newY)
	}

	wheelDelta := int32(mc.wheelVelocity * delta)
	if mc.slowMode {
		wheelDelta = int32(200 * delta)
	}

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

func (mc *MouseController) HandleKeyDown(vkCode uint32) bool {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.updateShortcutModifier(vkCode, true)

	if mc.locked {
		return false
	}

	if mc.altPressed && (vkCode == keyEnable || vkCode == VK_CAPSLOCK) {
		if !mc.enabled {
			mc.enabled = true
			mc.setCursorEnabled()
			mc.updateTrayIcon()
		} else {
			mc.enabled = false
			mc.reset()
			mc.restoreCursor()
			mc.updateTrayIcon()
		}
		return true
	}

	if !mc.enabled {
		return false
	}

	if mc.shouldPassThroughShortcut(vkCode) {
		return false
	}

	if vkCode == keyQuit || vkCode == 0x50 {
		mc.enabled = false
		mc.reset()
		mc.restoreCursor()
		mc.updateTrayIcon()
		return true
	}

	if vkCode == keyScreenSelect {
		mc.screenSelectMode = !mc.screenSelectMode
		return true
	}

	if mc.screenSelectMode {
		if vkCode == keyLeft {
			mc.prevMonitor()
			return true
		}
		if vkCode == keyRight {
			mc.nextMonitor()
			return true
		}
		return true
	}

	if vkCode == keySlowModifier {
		mc.slowMode = true
		return true
	}
	if vkCode == keyFastModifier || vkCode == 0x42 {
		mc.fastMode = true
		return true
	}

	if vkCode == keyUp {
		mc.movingUp = true
		return true
	}
	if vkCode == keyDown {
		mc.movingDown = true
		return true
	}
	if vkCode == keyLeft {
		mc.movingLeft = true
		return true
	}
	if vkCode == keyRight {
		mc.movingRight = true
		return true
	}

	if vkCode == keyLeftClick {
		mc.mouseDown(MOUSEEVENTF_LEFTDOWN)
		return true
	}
	if vkCode == keyRightClick {
		mc.mouseDown(MOUSEEVENTF_RIGHTDOWN)
		return true
	}
	if vkCode == keyMiddleClick {
		mc.mouseDown(MOUSEEVENTF_MIDDLEDOWN)
		return true
	}

	if vkCode == keyClickAndQuit {
		mc.mouseDown(MOUSEEVENTF_LEFTDOWN)
		mc.mouseUp(MOUSEEVENTF_LEFTUP)
		mc.enabled = false
		mc.reset()
		mc.restoreCursor()
		mc.updateTrayIcon()
		return true
	}

	if vkCode == keyToggleLeft {
		if mc.leftToggled {
			mc.mouseUp(MOUSEEVENTF_LEFTUP)
			mc.leftToggled = false
		} else {
			mc.mouseDown(MOUSEEVENTF_LEFTDOWN)
			mc.leftToggled = true
		}
		return true
	}

	if vkCode == keyToggleRight {
		if mc.rightToggled {
			mc.mouseUp(MOUSEEVENTF_RIGHTUP)
			mc.rightToggled = false
		} else {
			mc.mouseDown(MOUSEEVENTF_RIGHTDOWN)
			mc.rightToggled = true
		}
		return true
	}

	if vkCode == keyWheelUp {
		mc.wheelUp = true
		return true
	}
	if vkCode == keyWheelDown {
		mc.wheelDown = true
		return true
	}
	if vkCode == keyWheelLeft {
		mc.wheelLeft = true
		return true
	}
	if vkCode == keyWheelRight {
		mc.wheelRight = true
		return true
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

	if vkCode == keySlowModifier {
		mc.slowMode = false
		return true
	}
	if vkCode == keyFastModifier || vkCode == 0x42 {
		mc.fastMode = false
		return true
	}

	if vkCode == keyUp {
		mc.movingUp = false
		return true
	}
	if vkCode == keyDown {
		mc.movingDown = false
		return true
	}
	if vkCode == keyLeft {
		mc.movingLeft = false
		return true
	}
	if vkCode == keyRight {
		mc.movingRight = false
		return true
	}

	if vkCode == keyLeftClick {
		mc.mouseUp(MOUSEEVENTF_LEFTUP)
		return true
	}
	if vkCode == keyRightClick {
		mc.mouseUp(MOUSEEVENTF_RIGHTUP)
		return true
	}
	if vkCode == keyMiddleClick {
		mc.mouseUp(MOUSEEVENTF_MIDDLEUP)
		return true
	}

	if vkCode == keyWheelUp {
		mc.wheelUp = false
		return true
	}
	if vkCode == keyWheelDown {
		mc.wheelDown = false
		return true
	}
	if vkCode == keyWheelLeft {
		mc.wheelLeft = false
		return true
	}
	if vkCode == keyWheelRight {
		mc.wheelRight = false
		return true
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
			}
		}
	}
}

func (mc *MouseController) restoreCursor() {
	procSystemParametersInfo.Call(SPI_SETCURSORS, 0, 0, 0)
}

func (mc *MouseController) cleanup() {
	mc.restoreCursor()
	mc.removeTrayIcon()
	mc.Stop()
}

func (mc *MouseController) toggleEnabled() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if mc.locked {
		mc.updateTrayIcon()
		return
	}

	if mc.enabled {
		mc.enabled = false
		mc.reset()
		mc.restoreCursor()
	} else {
		mc.enabled = true
		mc.setCursorEnabled()
	}
	mc.updateTrayIcon()
}

func (mc *MouseController) toggleLock() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if mc.locked {
		mc.locked = false
		mc.updateTrayIcon()
		return
	}

	mc.locked = true
	if mc.enabled {
		mc.enabled = false
		mc.reset()
		mc.restoreCursor()
	}
	mc.updateTrayIcon()
}
