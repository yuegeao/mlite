package main

import "testing"

func newTestMC() *MouseController {
	mc := &MouseController{
		normalVelocity: 1800,
		slowVelocity:   400,
		fastVelocity:   4000,
	}
	mc.keys = mc.buildKeyTable()
	return mc
}

func TestGetEffectiveVelocity(t *testing.T) {
	mc := newTestMC()
	if v := mc.getEffectiveVelocity(); v != mc.normalVelocity {
		t.Errorf("默认速度 = %v; want %v", v, mc.normalVelocity)
	}
	mc.slowMode = true
	if v := mc.getEffectiveVelocity(); v != mc.slowVelocity {
		t.Errorf("慢速 = %v; want %v", v, mc.slowVelocity)
	}
	mc.slowMode = false
	mc.fastMode = true
	if v := mc.getEffectiveVelocity(); v != mc.fastVelocity {
		t.Errorf("快速 = %v; want %v", v, mc.fastVelocity)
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
