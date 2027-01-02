# CyberMLX for macOS

[English](#install) · [简体中文](#安装)

## Install

The menu bar app is built from source. Use Apple Silicon with macOS 15 or later, the macOS SDK, Swift 6.1 or later, Go 1.23 or later and Rust with Cargo. The build script compiles the pinned Inferrax revision and checks its version, architecture and license. If you already have a compatible build, set `INFERAX_BINARY` and `INFERAX_LICENSE_FILE` to its executable and license paths.

```bash
git clone https://github.com/ruimya/cybermlx.git
cd cybermlx
macOS/build.sh --install
open /Applications/CyberMLX.app
```

Omit `--install` to build only. The locally signed app in `dist/` includes the engine and model helper. Quit any running copy before upgrading. Neither the compiler nor a separate CLI installation is required at runtime.

## Switch and serve

1. Click the C in the menu bar. Pick an installed model or confirm the download size for a new one. The app prefers Qwen on first launch and remembers your choice.
2. Turn on **Local API**. **In use** appears when the server lists the expected model ID. Closing the panel keeps the API running. Quitting ends the server.
3. Click **Copy base URL**. Right-click the model to copy its ID. Switching models stops the previous process and interrupts active requests. Update the client's URL and model ID when you switch.

Use the gear for presets, Finder and refresh. Stop the API before changing presets or downloading or removing a model. Cancel a download from its row. Restarting reuses completed parts. If conversion was interrupted, clean up before retrying. Removal keeps the base and draft unless you explicitly select both for deletion.

The API listens on loopback without authentication. The app never edits client settings. The app and CLI share the default model folder. Avoid changing the same files from both at once. To start the selected model at launch, use `open /Applications/CyberMLX.app --args --start-api` when the app is closed.

## 安装

菜单栏版需要 Apple Silicon、macOS 15 或更高版本、macOS SDK、Swift 6.1、Go 1.23 或更高版本，以及带 Cargo 的 Rust。运行上面的安装命令即可。脚本编译固定版本的 Inferrax，检查版本、架构和许可证。已有兼容构建时，可用 `INFERAX_BINARY` 和 `INFERAX_LICENSE_FILE` 指定引擎和许可证。省略 `--install` 只生成本机签名的 `dist/CyberMLX.app`。升级前请先退出旧版。

点菜单栏的 C，选择模型，开启「本地 API」。显示「使用中」后，点「复制地址」，右键模型复制 ID。运行中切换会中断当前请求，客户端需要同步更新端口和 ID。关掉面板后服务继续运行，退出应用时停止。

齿轮里可切换预设、打开模型目录和刷新列表。切换预设、下载或卸载前先关闭服务。点未安装的模型确认下载量，下载中可取消，重试时复用已有分片。转换中断后可右键清理再重试。卸载默认保留底座与 DFlash2。

## Tests

Run `macOS/test.sh` for type checks, local server fixtures, live switching and cancellation. With a graphical login and a built app, `macOS/test.sh --desktop` also tests the floating windows and renders both localized previews into `dist/`. The following optional check loads the installed model and sends a small generation request. Stop other servers on its port first.

```bash
swiftc macOS/Sources/Service.swift macOS/Tests/Smoke.swift -o dist/Smoke
dist/Smoke "$PWD/dist/CyberMLX.app/Contents/Helpers/ModelHost" --generate
```
