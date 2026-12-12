# esp32-ai-usage — 桌面 AI 额度小摆件

一个立在桌面上的claude模型小硬件：**实时显示 Codex / Claude / ReClaude / Kimi / Antigravity / 中转站还剩多少额度**。
写代码前瞄一眼，就知道这个 5 小时窗口还能不能放开用、余额还剩几块钱。
## 它这样工作
Codex / Claude / ReClaude / Kimi / Antigravity 订阅显示 5 小时和 1 周窗口的剩余百分比与重置时间。Antigravity 页显示 Gemini 额度。

![百分比页](docs/images/eu_claude.JPEG)

中转站（API key 计费，支持 sub2api 和 newapi）：在监控对象中新增自定义对象，手动填写名称、Base URL 和 API key，OLED 显示独立类型图标和剩余余额。支持多个站点独立勾选和轮播（下图为旧版布局）：

![中转站页](docs/images/eu_token.JPEG)

## 亮点

- **屏幕支撑杆可拨动调节**：屏幕角度随手一拨就换，想立就立、想躺就躺；
  杆子里藏了颗波珠螺丝，拨动时**嘎嗒嘎嗒**的段落感，闲下来还能当解压玩具。

  ![拨动角度 1](docs/images/eu_show1.JPEG)
  ![拨动角度 2](docs/images/eu_show2.JPEG)

- **看得见它在干活**：Claude Code / Codex 正在跑任务时屏幕上有跑动的点，停下来等你授权时图标角上会跳出一个「!」角标——
  远远一瞥就知道该不该回去看终端（可选功能，设置里一键安装钩子）。
- **一根 USB 线搞定**：既供电又传数据，小硬件本身不联网、不存任何账号信息。
- **不消耗额度**：电脑端程序读的是本机已登录的 Codex / Claude / Kimi 凭据，
  调用客户端的用量接口。Antigravity 使用已登录的 `agy usage --json` 查询额度。
- **材料便宜好买**：核心就是一块 ESP32-C3 和一块 0.91 寸 OLED，动手部分只需焊 4 根线。

## 动手做一个（三步）

1. **备料** —— 清单和购买链接见 [docs/材料表.md](docs/材料表.md)
2. **组装** —— 焊线、装拨动杆、装壳，跟着图走：[docs/硬件安装.md](docs/硬件安装.md)
3. **装软件** —— 给 ESP32 刷固件，在电脑上运行 `esp32-ai-usage-mygo.exe`。[软件使用](docs/软件使用.md)

装好后把它插上电脑 USB，电脑端程序会自动找到它并开始显示。

## 工作原理（一句话版）

```
电脑端程序（查询本机已登录的客户端额度）
        │  USB 串口，每 4 秒发一屏
        ▼
ESP32-C3 ──I2C──> OLED 小屏（只负责显示，不联网）
```

想看协议细节的开发者请读 [PROTOCOL.md](PROTOCOL.md)。

## 常见问题

| 现象 | 处理 |
|---|---|
| 屏幕一直 `Waiting for PC...` | 电脑端程序没在跑，或串口没连上（看程序底部状态栏），见[软件使用](docs/软件使用.md) |
| 屏幕不亮 | 检查 OLED 四根线有没有焊对（VCC/GND/SDA/SCL），见[硬件安装](docs/硬件安装.md) |
| 某一页显示 `ERR` | 对应账号没登录、网络不通或端点没配对，见[软件使用](docs/软件使用.md)的常见问题表 |

## 给开发者

- `host-mygo/` 是 Windows 电脑端程序，使用 Go 和 MyGo 原生界面。推送 tag 时 GitHub Actions 会构建 exe。[构建说明](host-mygo/README.md)
- `firmware/`：ESP32 固件，PlatformIO + Arduino + U8g2
- `PROTOCOL.md`：电脑端 ↔ ESP32 的串口协议（一行 JSON = 一整屏）

欢迎 PR：支持更多中转站类型、更多板子/屏幕、macOS/Linux 端等。

## 安全提示

`~/.codex/auth.json`、`~/.claude/.credentials.json`、`~/.reclaude/device.json`、`~/.kimi-code/credentials/kimi-code.json` 等同密码。
本程序只在你的电脑本地读取它们、只用于调用对应的用量查询接口，不打印、不上传 token。
请不要把这些文件（以及 `~/.esp32-ai-usage-mygo/config.json`）提交到仓库或分享给别人。
