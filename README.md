# Virtual HID Mouse & Keyboard Controller

这是一个用于在 Windows 上通过串口（COM）向自定义硬件发送虚拟 HID 鼠标/键盘输入的项目。该项目包含一个 **Go 后端**（通过串口通信发送 HID 报文）和一个 **Web 前端**（通过 WebSocket 与后端通信并提供交互式 UI）。


## 90%代码由AI编写,包括firmware和readme.
## 固件适用于STM32F103ZET6
## 演示视频:https://www.bilibili.com/video/BV1cacXzKEsj/?vd_source=abe3a5669e6ce80bbc84341c8c30f51a
---

## 🧩 项目结构

- `controller/` - Go 后端项目
  - `main_web.go` - 启动 Web 服务器并连接串口设备
  - `hid/` - 负责把键盘/鼠标命令封装为 HID 报文并通过串口发送
  - `keyboard/`, `mouse/` - HID 键值映射及逻辑封装
  - `serial/` - 简易串口读写实现
  - `web/` - 静态 Web UI（含 `index.html` 与静态资源）

---

## ✅ 功能概览

- 通过串口发送 HID 键盘/鼠标报文（仿真输入设备）
- Web UI（内置于 Go 服务）支持：
  - 键盘按键、组合键、文本输入
  - 鼠标移动、点击、拖动、滚轮
  - 键盘/鼠标“同步模式”实时采集页面输入并转发到设备
- 后端提供 HTTP API 以及 WebSocket 命令接口

---

## 🚀 运行方法（Go 后端）

### 1) 前置依赖
- Go 1.21+ 
- Windows 环境（访问 COM 端口）
- 已连接的目标硬件（通过串口接收 HID 报文）

### 2) 启动服务
在项目根目录运行：

```sh
cd controller
go run main_web.go -com COM4 -port 8080
```

> ⚠️ Windows 上串口名称可能是 `COM1`、`COM3` 之类。若报错无法打开串口，可尝试使用 `\\.\COM4` 形式（如 `-com "\\.\\COM4"`）。

### 3) 访问 UI
在浏览器中打开：

```
http://localhost:8080
```

---

## 📡 WebSocket 与 API（可用于脚本/自动化）

后端监听 `/ws` WebSocket，用于发送控制指令；也提供一组 REST API（`/api/...`）以方便直接调用。

### WebSocket 消息格式

```json
{ "type": "<command>", "payload": { ... } }
```

常用命令：

| type | payload (示例) | 说明 |
|------|----------------|------|
| `keyboard.stroke` | `{ "key": "A", "modifier": null }` | 发送单次按键（包含 modifier） |
| `keyboard.type` | `{ "text": "Hello" }` | 发送文本 |
| `keyboard.release-all` | `{}` | 释放所有按键 |
| `mouse.move` | `{ "x": 10, "y": -5 }` | 发送相对移动 |
| `mouse.click` | `{ "button": "left" }` | 单击 |
| `mouse.press-button` | `{ "button": "left" }` | 按下鼠标按钮 |
| `mouse.release-button` | `{ "button": "left" }` | 释放鼠标按钮 |
| `mouse.scroll` | `{ "delta": 1 }` | 滚轮 | 

### HTTP API 示例

```sh
curl -X POST http://localhost:8080/api/keyboard/type -H "Content-Type: application/json" -d '{"text":"Hello"}'
```

---

## 🧠 串口协议（HID 报文格式）

后端将键盘/鼠标命令转换为如下格式（字节）：

- **键盘（8 字节）**
  - `0x01`（命令类型）
  - `modifier`（1 字节）
  - `reserved`（1 字节）
  - `keycode[6]`（6 字节）

- **鼠标（5 字节）**
  - `0x02`（命令类型）
  - `buttons`（1 字节）
  - `x`（1 字节，相对移动）
  - `y`（1 字节，相对移动）
  - `wheel`（1 字节）

---

## 🧪 调试建议

- 如果串口打开失败，请确认：
  - 端口号正确
  - 没有其他程序占用该串口（例如串口调试助手）
  - 在 Windows 下可尝试管理员权限运行

- 如果 WebSocket 无法连接：
  - 检查后端日志是否成功启动并监听端口
  - 确认浏览器访问的端口与后端 `-port` 相同

---

## 🧩 组件说明（快速定位）

- `controller/main_web.go`：程序入口（解析命令行、启动 Gin、挂载路由）
- `controller/web/`：后端路由与 WebSocket 实现
- `controller/hid/`：HID 报文组装与串口发送逻辑
- `controller/web/index.html`：前端 UI（静态单文件）

---

## 🧰 进一步开发建议

- 如果你想增强前端页面，可以直接修改 `controller/web/index.html` 或使用 `controller/web/src` 中的 Vue 组件（在本仓库中已包含 Vue 源代码）。
- 若需要更复杂的串口控制，可在 `controller/serial` 下扩展读写功能、添加设备探测或串口重试逻辑。

---

如果你需要我帮你补充更具体的使用场景、接口文档或开发指南，请告诉我具体想要实现的功能。