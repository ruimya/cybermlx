# CyberMLX for macOS

[English](#install) · [简体中文](#安装)

## Install

Use Apple Silicon with macOS 15 or later. For Qwen, allow about 45 GB of free space and 32 GiB of unified memory. The download is about 37.4 GB on a clean installation.

Download **CyberMLX-arm64** from the **Artifacts** section of a [successful main build](https://github.com/ruimya/cybermlx/actions/workflows/ci.yml?query=branch%3Amain+status%3Asuccess) while signed in to GitHub. Unzip it. In the extracted folder, run `shasum -a 256 -c CyberMLX-arm64.dmg.sha256` to check the image for corruption. Open the DMG, drag CyberMLX into Applications and launch it from there. The app includes its own engine. Model files download only after confirmation.

These builds are ad hoc signed and have no Apple notarization. If macOS blocks launch, use a local source build. Quit any running copy before upgrading.

### Build from source

Install the macOS SDK, Swift 6.1 or later, Go 1.23 or later and Rust with Cargo. The build script compiles the pinned Inferrax revision and checks its version, architecture and license. If you already have a compatible build, set `INFERAX_BINARY` and `INFERAX_LICENSE_FILE` to its executable and license paths.

```bash
git clone https://github.com/ruimya/cybermlx.git
cd cybermlx
macOS/build.sh --install
open /Applications/CyberMLX.app
```

Omit `--install` to build only. The locally signed app in `dist/` includes the engine and model helper. Run `macOS/package.sh` after building to create and check a DMG. Neither the compiler nor a separate CLI installation is required at runtime.

## Switch and serve

1. Click the stacked layers in the menu bar. Pick an installed model or confirm the download size for a new one. The app prefers Qwen on first launch and remembers your choice.
2. Turn on **Local API**. **In use** appears when the server lists the expected model ID. Closing the panel keeps the API running. Quitting ends the server.
3. Click **Copy base URL**. Right-click the model to copy its ID. Switching models stops the previous process and interrupts active requests. Update the client's URL and model ID when you switch.

Use the gear for presets, Finder and refresh. Stop the API before changing presets or downloading or removing a model. Cancel a download from its row. Restarting reuses completed parts. If conversion was interrupted, clean up before retrying. Removal keeps the base and draft unless you explicitly select both for deletion.

The API listens on loopback without authentication. The app never edits client settings. The app and CLI share the default model folder. Avoid changing the same files from both at once. To start the selected model at launch, use `open /Applications/CyberMLX.app --args --start-api` when the app is closed.

## 安装

需要 Apple Silicon 和 macOS 15 或更高版本。Qwen 建议 32 GiB 统一内存，预留约 45 GB 空间。首次下载约 37.4 GB。

登录 GitHub，在[主分支成功构建](https://github.com/ruimya/cybermlx/actions/workflows/ci.yml?query=branch%3Amain+status%3Asuccess)底部下载 **CyberMLX-arm64**。解压后，可在该目录运行 `shasum -a 256 -c CyberMLX-arm64.dmg.sha256` 检查镜像是否损坏。打开 DMG，把应用拖进「应用程序」，从那里启动。镜像内置推理引擎，确认后才下载模型。

测试版只有本地签名，未经 Apple 公证。如 macOS 阻止启动，可使用上面的源码构建命令。源码构建需要 macOS SDK、Swift 6.1、Go 1.23 或更高版本，以及带 Cargo 的 Rust。运行上面的安装命令即可。脚本编译固定版本的 Inferrax，检查版本、架构和许可证。已有兼容构建时，可用 `INFERAX_BINARY` 和 `INFERAX_LICENSE_FILE` 指定引擎和许可证。省略 `--install` 只生成本机签名的 `dist/CyberMLX.app`。升级前请先退出旧版。

点菜单栏的叠层图标，选择模型，开启「本地 API」。显示「使用中」后，点「复制地址」，右键模型复制 ID。运行中切换会中断当前请求，客户端需要同步更新端口和 ID。关掉面板后服务继续运行，退出应用时停止。

齿轮里可切换预设、打开模型目录和刷新列表。切换预设、下载或卸载前先关闭服务。点未安装的模型确认下载量，下载中可取消，重试时复用已有分片。转换中断后可右键清理再重试。卸载默认保留底座与 DFlash2。

## Tests

Run `macOS/test.sh` for type checks, local server fixtures, live switching and cancellation. With a graphical login and a built app, `macOS/test.sh --desktop` also tests the floating windows and renders both localized previews into `dist/`. The following optional check loads the installed model and sends a small generation request. Stop other servers on its port first.

```bash
swiftc macOS/Sources/Service.swift macOS/Tests/Smoke.swift -o dist/Smoke
dist/Smoke "$PWD/dist/CyberMLX.app/Contents/Helpers/ModelHost" --generate
```
