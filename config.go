package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	Keys           KeyConfig   `json:"keys"`
	Speed          SpeedConfig `json:"speed"`
	CurorStylePath string      `json:"curorStylePath"`
	WrapAround     *bool       `json:"wrapAround"` // 屏幕边缘回绕，默认开启；false 时禁用
}

type KeyConfig struct {
	Enable       string `json:"enable"`
	Quit         string `json:"quit"`
	Up           string `json:"up"`
	Down         string `json:"down"`
	Left         string `json:"left"`
	Right        string `json:"right"`
	LeftClick    string `json:"leftClick"`
	RightClick   string `json:"rightClick"`
	MiddleClick  string `json:"middleClick"`
	WheelUp      string `json:"wheelUp"`
	WheelDown    string `json:"wheelDown"`
	WheelLeft    string `json:"wheelLeft"`
	WheelRight   string `json:"wheelRight"`
	SlowModifier string `json:"slowModifier"`
	FastModifier string `json:"fastModifier"`
	SpeedCycle   string `json:"speedCycle"`
	ScreenSelect string `json:"screenSelect"`
	ToggleLeft   string `json:"toggleLeft"`
	ToggleRight  string `json:"toggleRight"`
	ClickAndQuit string `json:"clickAndQuit"`
}

type SpeedConfig struct {
	NormalVelocity float64 `json:"normalVelocity"`
	SlowVelocity   float64 `json:"slowVelocity"`
	FastVelocity   float64 `json:"fastVelocity"`
	WheelSpeed     float64 `json:"wheelSpeed"`
}

var config Config

var keyNameToVK = map[string]uint32{
	"a": 0x41, "b": 0x42, "c": 0x43, "d": 0x44, "e": 0x45, "f": 0x46, "g": 0x47,
	"h": 0x48, "i": 0x49, "j": 0x4A, "k": 0x4B, "l": 0x4C, "m": 0x4D, "n": 0x4E,
	"o": 0x4F, "p": 0x50, "q": 0x51, "r": 0x52, "s": 0x53, "t": 0x54, "u": 0x55,
	"v": 0x56, "w": 0x57, "x": 0x58, "y": 0x59, "z": 0x5A,
	"0": 0x30, "1": 0x31, "2": 0x32, "3": 0x33, "4": 0x34,
	"5": 0x35, "6": 0x36, "7": 0x37, "8": 0x38, "9": 0x39,
	"semicolon": 0xBA, "quote": 0xDE, "comma": 0xBC, "period": 0xBE,
	"slash": 0xBF, "backslash": 0xDC, "bracketleft": 0xDB, "bracketright": 0xDD,
	"minus": 0xBD, "equal": 0xBB, "backquote": 0xC0,
	"space": 0x20, "enter": 0x0D, "tab": 0x09, "escape": 0x1B, "backspace": 0x08,
	"shift": 0xA0, "lshift": 0xA0, "rshift": 0xA1,
	"ctrl": 0xA2, "lctrl": 0xA2, "rctrl": 0xA3,
	"alt": 0xA4, "lalt": 0xA4, "ralt": 0xA5,
	"capslock": 0x14,
	"up":       0x26, "down": 0x28, "left": 0x25, "right": 0x27,
	"f1": 0x70, "f2": 0x71, "f3": 0x72, "f4": 0x73, "f5": 0x74, "f6": 0x75,
	"f7": 0x76, "f8": 0x77, "f9": 0x78, "f10": 0x79, "f11": 0x7A, "f12": 0x7B,
}

// 常用虚拟键码常量
const (
	VK_LALT     uint32 = 0xA4
	VK_RALT     uint32 = 0xA5
	VK_LSHIFT   uint32 = 0xA0
	VK_LCONTROL uint32 = 0xA2
	VK_RCONTROL uint32 = 0xA3
	VK_LWIN     uint32 = 0x5B
	VK_RWIN     uint32 = 0x5C
	VK_CAPSLOCK uint32 = 0x14
	VK_P        uint32 = 0x50
	VK_B        uint32 = 0x42
)

// 默认键位（可在其他文件直接使用）
var (
	keyEnable       uint32 = 0x45 // E
	keyQuit         uint32 = 0x51 // Q
	keyUp           uint32 = 0x49 // I
	keyDown         uint32 = 0x4B // K
	keyLeft         uint32 = 0x4A // J
	keyRight        uint32 = 0x4C // L
	keyLeftClick    uint32 = 0x46 // F
	keyRightClick   uint32 = 0x44 // D
	keyMiddleClick  uint32 = 0x54 // T
	keyWheelUp      uint32 = 0x4D // M
	keyWheelDown    uint32 = 0xBC // ,
	keyWheelLeft    uint32 = 0x4E // N
	keyWheelRight   uint32 = 0xBE // .
	keySlowModifier uint32 = 0xA0 // LShift
	keyFastModifier uint32 = 0x56 // V
	keySpeedCycle   uint32 = 0x52 // R
	keyScreenSelect uint32 = 0x43 // C
	keyToggleLeft   uint32 = 0x48 // H
	keyToggleRight  uint32 = 0x47 // G
	keyClickAndQuit uint32 = 0xBA // ;
)

var configPath string

// findConfigPath 返回配置文件的路径，找不到返回空串。
func findConfigPath() string {
	if configPath != "" {
		return configPath
	}
	paths := []string{
		"config.json",
		filepath.Join(filepath.Dir(os.Args[0]), "config.json"),
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			configPath = p
			return configPath
		}
	}
	return ""
}

func loadConfig() {
	p := findConfigPath()
	if p == "" {
		logger.Println("warning: 未找到 config.json，使用默认配置")
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		logger.Printf("warning: 读取 config.json 失败: %v", err)
		return
	}
	if err := json.Unmarshal(data, &config); err != nil {
		logger.Printf("warning: config.json 解析失败: %v，使用默认配置", err)
		return
	}
	logger.Println("已加载 config.json")
}

// applyAllKeyConfig 把配置的键位映射到全局键码。
// 必须在 mc.mu 下调用（见 MouseController.applyConfig），保证与钩子回调的读取同步。
func applyAllKeyConfig() {
	applyKeyConfig(config.Keys.Enable, &keyEnable)
	applyKeyConfig(config.Keys.Quit, &keyQuit)
	applyKeyConfig(config.Keys.Up, &keyUp)
	applyKeyConfig(config.Keys.Down, &keyDown)
	applyKeyConfig(config.Keys.Left, &keyLeft)
	applyKeyConfig(config.Keys.Right, &keyRight)
	applyKeyConfig(config.Keys.LeftClick, &keyLeftClick)
	applyKeyConfig(config.Keys.RightClick, &keyRightClick)
	applyKeyConfig(config.Keys.MiddleClick, &keyMiddleClick)
	applyKeyConfig(config.Keys.WheelUp, &keyWheelUp)
	applyKeyConfig(config.Keys.WheelDown, &keyWheelDown)
	applyKeyConfig(config.Keys.WheelLeft, &keyWheelLeft)
	applyKeyConfig(config.Keys.WheelRight, &keyWheelRight)
	applyKeyConfig(config.Keys.SlowModifier, &keySlowModifier)
	applyKeyConfig(config.Keys.FastModifier, &keyFastModifier)
	applyKeyConfig(config.Keys.SpeedCycle, &keySpeedCycle)
	applyKeyConfig(config.Keys.ScreenSelect, &keyScreenSelect)
	applyKeyConfig(config.Keys.ToggleLeft, &keyToggleLeft)
	applyKeyConfig(config.Keys.ToggleRight, &keyToggleRight)
	applyKeyConfig(config.Keys.ClickAndQuit, &keyClickAndQuit)
}

// reloadConfig 重新读取配置并应用到控制器。必须在托盘 goroutine 上执行，
// 避免 setCursorEnabled / applyConfig 对 config 全局的并发读写。
func reloadConfig(mc *MouseController) {
	p := findConfigPath()
	if p == "" {
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		logger.Printf("error: 热重载读取配置失败: %v", err)
		return
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		logger.Printf("error: 热重载配置解析失败: %v", err)
		return
	}
	config = c
	mc.applyConfig()
	logger.Println("配置已热重载")
}

// startConfigWatch 轮询配置文件 mtime，变化时在托盘 goroutine 上热重载。
func startConfigWatch(mc *MouseController) {
	lastMod := time.Time{}
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-mc.stopCh:
				return
			case <-ticker.C:
				p := findConfigPath()
				if p == "" {
					continue
				}
				info, err := os.Stat(p)
				if err != nil {
					continue
				}
				if !lastMod.IsZero() && info.ModTime().After(lastMod) {
					requestTray(func() { reloadConfig(mc) })
				}
				lastMod = info.ModTime()
			}
		}
	}()
}

func applyKeyConfig(name string, vk *uint32) {
	if name == "" {
		return
	}
	name = strings.ToLower(name)
	if code, ok := keyNameToVK[name]; ok {
		*vk = code
	}
}
