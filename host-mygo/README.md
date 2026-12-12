# ESP32 AI 额度表 · MyGo 原生 UI

Windows 电脑端使用 **MyGo v0.5.5 原生 UI**，通过 Direct3D 11 绘制。

## 构建与运行

需要 Go **1.27.1+**，不需要 MinGW、Bun、Node.js 或 CGO。

```powershell
cd host-mygo
$env:CGO_ENABLED = '0'
go test ./...
go build -trimpath -ldflags '-s -w -H=windowsgui' -o bin/esp32-ai-usage-mygo.exe .
.\bin\esp32-ai-usage-mygo.exe
```

也可双击 `build.bat` 构建。可执行文件支持第一个位置参数指定配置文件：

```powershell
.\bin\esp32-ai-usage-mygo.exe D:\configs\usage.json
```

## 开机静默启动

勾选「开机启动」并保存后，程序通过当前用户的
`HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 中的 `ESP32AICredits`
在登录 Windows 时启动，无需管理员权限。自启命令包含 exe 的绝对路径、`--autostart`
和配置文件的绝对路径。

自启只显示托盘和已开启的桌面悬浮窗，不弹出设置窗口；点击托盘或手动双击 exe
即可显示设置。自启遇到已有实例也不会唤起窗口。托盘创建失败时会显示设置窗口，保留操作入口。

同目录同文件名覆盖更新后，自启继续有效。exe 改名或移动目录后，需要手动运行一次新位置的程序；
只要配置中仍启用自启，程序就会自动更新注册表（旧版自启命令也会迁移）。
若改名或移动后从未运行新程序，注册表仍指向旧路径，不会自动寻找新 exe；旧文件仍存在时会启动旧版。

## 已实现的对应功能

- Codex、Claude、ReClaude、Kimi 和 Antigravity 可多选，按间隔轮播，支持失败重试和本地缓存。
- Antigravity 使用已登录的 `agy` 1.5.22+ 执行 `agy usage --json`。Gemini 和 Claude/GPT 模型组分别显示 5 小时和 1 周的剩余百分比及重置时间。[Antigravity CLI 额度说明](https://antigravity.google/docs/cli/commands/usage/)
- 自定义 sub2api / newapi 余额监控：新增、编辑、删除、多选、名称与输入校验。编辑保存前均为草稿。
- USB 串口自动发现、断线重连、OLED 亮度、JSON 测试命令。
- 五款可切换悬浮窗：雾白卡片、曜石仪表、极简窄条、横向一行、竖向四行；**默认横向一行，136×24**。竖向四行为 **44×88**。
- 两款极小布局只显示两组余量，整块可拖动；Windows 悬停显示来源与重置时间，右键菜单提供完整详情、样式、置顶/置底与关闭操作。旧版口袋数字配置自动迁移到横向一行，其他已选样式保留。
- 悬浮窗独立宽高、不透明度、拖动移动、尺寸/位置保存、回到右上角。常规三款支持原生边缘缩放；两款极小布局通过主窗口的宽高设置调整尺寸，以免隐藏边框占用显示区域。
- 置顶 / 置底，图钉状态即时切换；悬浮窗菜单和主界面使用同一份显示设置。
- 设置、测试命令、活动日志三个页签；日志有 500 行上限，展示串口与 CLI 工作状态。
- 单实例唤起、关窗隐藏到托盘、托盘左键显示/右键菜单、开机启动与工作状态钩子管理。

## 配置与旧版迁移

默认配置为 `%USERPROFILE%\.esp32-ai-usage-mygo\config.json`，日志和额度缓存也位于该目录。

首次默认启动时，如果旧版配置存在，会从 `%USERPROFILE%\.esp32-ai-usage\config.json` 导入设置。导入后可在「设置」中开启开机启动。

单实例端口依次尝试 `42737`、`32737`、`22737`。在「运行标志钩子」点击「安装」，可将旧版 Claude / Codex 钩子更新到 `127.0.0.1:42736`。

## 验证与预览

```powershell
go test ./...
go vet ./...
.\bin\esp32-ai-usage-mygo.exe --preview D:\temp\usage-preview.json
```

Windows 桌面环境可设置 `$env:ESP32_NATIVE_UI_TESTS = '1'` 后运行 `go test -count=1 ./...`，额外验证普通关窗隐藏、托盘退出结束进程，以及退出时保留悬浮窗设置。测试使用独立子进程和临时配置，不连接真实串口或查询账号额度。

设置 `$env:ESP32_ANTIGRAVITY_LIVE_TEST = '1'` 后运行 `go test -count=1 -v -run TestAntigravityLive`，可用本机已登录的 Antigravity CLI 验证额度采集与轮播数据。

`--preview` 不启动网络查询、串口、凭据监听，也不安装钩子或修改自启；使用指定配置，可在其中设置 `"desktop_overlay": true` 显示固定的示例额度。普通设置和样式调整只保存到传入的预览配置。预览悬浮窗会显示在任务切换器中，便于独立检查；正常运行使用不抢焦点的工具窗。预览仍使用自己的单实例通道，应先退出正在运行的 MyGo 版。

原生 UI 测试通过 `ui.NewTester` 在无窗口环境验证页签、草稿保存、校验、样式、图钉和显示状态。可用 `MYGO_SNAPSHOT_DIR` 环境变量运行截图测试，导出原生视图渲染结果。
