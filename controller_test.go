package main

import (
	"testing"
	"unsafe"
)

func newTestMC() *MouseController {
	mc := &MouseController{
		normalVelocity: 1800,
		slowVelocity:   400,
		fastVelocity:   4000,
		wheelVelocity:  1200,
		speedLevel:     1, // 默认中速
		wrapAround:     true,
	}
	mc.keys = mc.buildKeyTable()
	return mc
}

func TestWheelDeltaFor(t *testing.T) {
	mc := newTestMC()
	delta := 0.016

	// 默认（中速）→ wheelVelocity
	if got := mc.wheelDeltaFor(delta); got != int32(mc.wheelVelocity*delta) {
		t.Errorf("默认滚轮增量 = %d; want %d", got, int32(mc.wheelVelocity*delta))
	}

	// 慢速（Shift）→ 固定 200
	mc.slowMode = true
	if got := mc.wheelDeltaFor(delta); got != int32(200*delta) {
		t.Errorf("慢速滚轮增量 = %d; want %d", got, int32(200*delta))
	}
	mc.slowMode = false

	// 快速（V/B）→ fastVelocity，应明显快于默认
	mc.fastMode = true
	fast := mc.wheelDeltaFor(delta)
	normal := int32(mc.wheelVelocity * delta)
	if fast <= normal {
		t.Errorf("快速滚轮增量 %d 应大于默认 %d", fast, normal)
	}
	if got := fast; got != int32(mc.fastVelocity*delta) {
		t.Errorf("快速滚轮增量 = %d; want %d", got, int32(mc.fastVelocity*delta))
	}
	mc.fastMode = false
}

// TestInputStructSize 校验 SendInput 结构体与 C 布局一致（cbSize 必须匹配）。
func TestInputStructSize(t *testing.T) {
	ptrSize := unsafe.Sizeof(uintptr(0))
	var wantInput, wantMouse uintptr
	if ptrSize == 8 {
		wantInput, wantMouse = 40, 32 // x64
	} else {
		wantInput, wantMouse = 28, 24 // x86
	}
	if got := unsafe.Sizeof(INPUT{}); got != wantInput {
		t.Errorf("sizeof(INPUT) = %d; want %d", got, wantInput)
	}
	if got := unsafe.Sizeof(MOUSEINPUT{}); got != wantMouse {
		t.Errorf("sizeof(MOUSEINPUT) = %d; want %d", got, wantMouse)
	}
}

func TestGetEffectiveVelocity(t *testing.T) {
	mc := newTestMC()

	// 默认档位（1=中速）→ 普通速度
	if v := mc.getEffectiveVelocity(); v != mc.normalVelocity {
		t.Errorf("默认速度 = %v; want %v", v, mc.normalVelocity)
	}

	// 按住 Shift 慢速覆盖档位
	mc.slowMode = true
	if v := mc.getEffectiveVelocity(); v != mc.slowVelocity {
		t.Errorf("慢速 = %v; want %v", v, mc.slowVelocity)
	}
	mc.slowMode = false

	// 按住 V 快速覆盖档位
	mc.fastMode = true
	if v := mc.getEffectiveVelocity(); v != mc.fastVelocity {
		t.Errorf("快速 = %v; want %v", v, mc.fastVelocity)
	}
	mc.fastMode = false

	// 档位 0 = 慢速
	mc.speedLevel = 0
	if v := mc.getEffectiveVelocity(); v != mc.slowVelocity {
		t.Errorf("档位0 = %v; want %v", v, mc.slowVelocity)
	}

	// 档位 2 = 快速
	mc.speedLevel = 2
	if v := mc.getEffectiveVelocity(); v != mc.fastVelocity {
		t.Errorf("档位2 = %v; want %v", v, mc.fastVelocity)
	}
}

func TestCycleSpeed(t *testing.T) {
	mc := newTestMC()
	if mc.speedLevel != 1 {
		t.Fatalf("默认档位应为 1(中速)，got %d", mc.speedLevel)
	}
	mc.cycleSpeed() // 1 → 2
	if mc.speedLevel != 2 {
		t.Errorf("循环后应为 2，got %d", mc.speedLevel)
	}
	mc.cycleSpeed() // 2 → 0
	if mc.speedLevel != 0 {
		t.Errorf("循环后应为 0，got %d", mc.speedLevel)
	}
	mc.cycleSpeed() // 0 → 1
	if mc.speedLevel != 1 {
		t.Errorf("循环后应为 1，got %d", mc.speedLevel)
	}
}

func TestWrapRect(t *testing.T) {
	// 右边界回绕到左边界
	if x, _ := wrapRect(1920, 500, 0, 0, 1920, 1080); x != 0 {
		t.Errorf("右越界应回绕到 0，got %d", x)
	}
	// 左边界回绕到右边界
	if x, _ := wrapRect(-1, 500, 0, 0, 1920, 1080); x != 1919 {
		t.Errorf("左越界应回绕到 1919，got %d", x)
	}
	// 下边界回绕到上边界
	if _, y := wrapRect(500, 1080, 0, 0, 1920, 1080); y != 0 {
		t.Errorf("下越界应回绕到 0，got %d", y)
	}
	// 上边界回绕到下边界
	if _, y := wrapRect(500, -1, 0, 0, 1920, 1080); y != 1079 {
		t.Errorf("上越界应回绕到 1079，got %d", y)
	}
	// 边界内不改变
	if x, y := wrapRect(100, 100, 0, 0, 1920, 1080); x != 100 || y != 100 {
		t.Errorf("边界内不应改变，got (%d,%d)", x, y)
	}
	// 非法尺寸（0 宽高）不改变
	if x, y := wrapRect(100, 100, 0, 0, 0, 0); x != 100 || y != 100 {
		t.Errorf("非法尺寸不应改变，got (%d,%d)", x, y)
	}
	// 负坐标虚拟屏幕（第二显示器在左侧）
	if x, _ := wrapRect(-960, 0, -1920, 0, 1920, 1080); x != -960 {
		t.Errorf("负坐标屏幕内不应改变，got %d", x)
	}
	if x, _ := wrapRect(-1921, 0, -1920, 0, 1920, 1080); x != -1 {
		t.Errorf("负坐标屏幕左越界应回绕到 -1，got %d", x)
	}
}

func TestShouldPassThroughShortcut(t *testing.T) {
	mc := newTestMC()
	if mc.shouldPassThroughShortcut(0) {
		t.Error("无修饰键时应返回 false")
	}
	mc.ctrlPressed = true
	if !mc.shouldPassThroughShortcut(0) {
		t.Error("Ctrl 按下时应返回 true")
	}
	mc.ctrlPressed = false
	mc.winPressed = true
	if !mc.shouldPassThroughShortcut(0) {
		t.Error("Win 按下时应返回 true")
	}
	mc.winPressed = false
	mc.altPressed = true
	if !mc.shouldPassThroughShortcut(0) {
		t.Error("Alt 按下时应返回 true")
	}
}

func TestIsShortcutModifierKey(t *testing.T) {
	for _, vk := range []uint32{VK_LALT, VK_RALT, VK_LCONTROL, VK_RCONTROL, VK_LWIN, VK_RWIN} {
		if !isShortcutModifierKey(vk) {
			t.Errorf("%#x 应为快捷修饰键", vk)
		}
	}
	if isShortcutModifierKey(VK_LSHIFT) {
		t.Error("Shift 不应被视为快捷修饰键")
	}
	if isShortcutModifierKey(0x45) {
		t.Error("普通键不应被视为修饰键")
	}
}

func TestHandleKeyDownMovement(t *testing.T) {
	mc := newTestMC()
	mc.enabled = true

	if !mc.HandleKeyDown(keyUp) {
		t.Fatal("按下移动键应被处理")
	}
	if !mc.movingUp {
		t.Fatal("movingUp 应为 true")
	}
	if !mc.HandleKeyUp(keyUp) {
		t.Fatal("松开移动键应被处理")
	}
	if mc.movingUp {
		t.Fatal("movingUp 应为 false")
	}
}

func TestHandleKeyDownWhenDisabled(t *testing.T) {
	mc := newTestMC()
	mc.enabled = false
	if mc.HandleKeyDown(keyUp) {
		t.Fatal("未启用时移动键不应被处理")
	}
	if mc.movingUp {
		t.Fatal("未启用时不应设置移动标志")
	}
}

func TestScreenSelectMode(t *testing.T) {
	mc := newTestMC()
	mc.enabled = true

	if !mc.HandleKeyDown(keyScreenSelect) {
		t.Fatal("按下 C 应被处理")
	}
	if !mc.screenSelectMode {
		t.Fatal("screenSelectMode 应为 true")
	}

	// 屏幕选择模式下任意按键都该被吞掉，且不触发移动
	if !mc.HandleKeyDown(keyUp) {
		t.Fatal("屏幕选择模式下的按键应被吞掉")
	}
	if mc.movingUp {
		t.Fatal("屏幕选择模式下不应触发移动")
	}

	if !mc.HandleKeyDown(keyScreenSelect) {
		t.Fatal("再次按下 C 应退出屏幕选择模式")
	}
	if mc.screenSelectMode {
		t.Fatal("screenSelectMode 应为 false")
	}
}
