# MouseMaster Lite (Go Edition)

一个轻量级的键盘控制鼠标工具，使用 Go 语言编写。

## 功能

- **Normal Mode**: 使用 IJKL 键移动鼠标光标
- **Screen Selection Mode**: 在多显示器间快速切换

## 按键说明

| 按键 | 功能 |
|------|------|
| `Alt + E` 或 `Alt + CapsLock` | 启用/禁用鼠标控制 |
| `I` / `K` / `J` / `L` | 上 / 下 / 左 / 右 移动 |
| `Shift` (按住) | 慢速模式 |
| `V` 或 `B` (按住) | 快速模式 |
| `;` (分号) | 左键点击 |
| `'` (引号) | 右键点击 |
| `N` | 切换左键按住状态 |
| `,` / `M` | 滚轮向上/向下 |
| `U` / `O` | 滚轮向左/向右 |
| `C` | 进入屏幕选择模式 |
| `Q` 或 `P` | 禁用鼠标控制 |

### 屏幕选择模式

按 `C` 进入屏幕选择模式后：
- `J` / `L` - 切换到上一个/下一个显示器
- 再次按 `C` 返回普通模式

## 编译

```bash
cd mousemaster-lite
go build -ldflags="-H windowsgui" -o mousemaster-lite.exe
```

如果想保留控制台窗口（方便调试）：
```bash
go build -o mousemaster-lite.exe
```

## 运行

```bash
./mousemaster-lite.exe
```

## 与原版 mousemaster 的区别

- ✅ 保留: Normal mode (IJKL 移动)
- ✅ 保留: Screen selection mode (多显示器切换)
- ✅ 保留: 速度控制 (加速/减速)
- ✅ 保留: 鼠标按键和滚轮
- ❌ 移除: Hint mode
- ❌ 移除: Grid mode
- ❌ 移除: 配置文件系统
- ❌ 移除: 视觉指示器覆盖层

代码量从原版的约 15000+ 行 Java 精简到约 500 行 Go。
