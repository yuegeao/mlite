package main

import "testing"

func TestKeyNameToVK(t *testing.T) {
	tests := map[string]uint32{
		"a": 0x41, "z": 0x5A, "0": 0x30, "9": 0x39,
		"semicolon": 0xBA, "comma": 0xBC, "period": 0xBE, "m": 0x4D, "n": 0x4E,
		"space": 0x20, "enter": 0x0D, "lshift": 0xA0, "rshift": 0xA1,
		"capslock": 0x14, "f1": 0x70, "f12": 0x7B,
	}
	for name, want := range tests {
		got, ok := keyNameToVK[name]
		if !ok || got != want {
			t.Errorf("keyNameToVK[%q] = %#x, %v; want %#x, true", name, got, ok, want)
		}
	}
}

func TestApplyKeyConfig(t *testing.T) {
	vk := uint32(0)
	applyKeyConfig("f5", &vk)
	if vk != 0x74 {
		t.Errorf(`applyKeyConfig("f5") = %#x; want 0x74`, vk)
	}

	// 空字符串不修改
	vk = 0x41
	applyKeyConfig("", &vk)
	if vk != 0x41 {
		t.Errorf("空配置不应修改 vk，got %#x", vk)
	}

	// 未知键名不修改
	applyKeyConfig("notakey", &vk)
	if vk != 0x41 {
		t.Errorf("未知键名不应修改 vk，got %#x", vk)
	}

	// 大小写不敏感
	vk = 0
	applyKeyConfig("CAPSLOCK", &vk)
	if vk != 0x14 {
		t.Errorf(`applyKeyConfig("CAPSLOCK") = %#x; want 0x14`, vk)
	}
}
