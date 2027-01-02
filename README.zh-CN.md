<p align="center"><img src="docs/images/icon.png" alt="" width="96"></p>
<h1 align="center">CyberMLX</h1>
<p align="center"><strong>在 Mac 上跑 Qwen 和 Inkling，让编辑器直接调用本机模型。</strong></p>
<p align="center">
  <a href="README.md">English</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="macOS/README.md#安装">菜单栏应用</a> ·
  <a href="docs/apple-silicon-tuning.md">性能调优</a> ·
  <a href="docs/troubleshooting.md">故障排查</a>
</p>

<p align="center"><img src="docs/images/tray-zh-Hans.png" width="598" alt="CyberMLX 菜单栏打开了预设面板，已选中 Qwen，Inkling 可以下载"></p>

CyberMLX 复用 Mac 上已有的 MLX 底座，只下载 Cyber 版本改动过的张量片段。转换和校验完成后，从菜单栏选模型、开服务，就能在支持 OpenAI 接口的编辑器中使用。也可以通过命令行自动完成这些步骤。

## 快速开始

需要 Apple Silicon Mac，建议至少有 32 GiB 统一内存。首次安装 Qwen 预留约 45 GB 磁盘空间。菜单栏和命令行共用 `~/Models`。同一个端口只启动一个服务。

### 菜单栏版 · macOS 15+

1. 登录 GitHub，打开[主分支最近一次成功构建](https://github.com/ruimya/cybermlx/actions/workflows/ci.yml?query=branch%3Amain+status%3Asuccess)，在 **Artifacts** 下载 **CyberMLX-arm64** 并解压。
2. 打开 DMG，将 **CyberMLX** 拖进「应用程序」。已内置推理引擎，无需安装开发工具。测试版只有本地签名，未经 Apple 公证，首次打开可能受阻。详见[校验与源码安装](macOS/README.md#安装)。
3. 启动 CyberMLX，点菜单栏的叠层图标，选择 **Qwen** 并确认下载。开启「本地 API」，显示「使用中」后点「复制地址」。右键模型可复制 ID。

### 命令行版 · Homebrew

Homebrew 会安装命令行程序和推理引擎。请先确认信任该仓库。旧版 Homebrew 缺少 `brew trust` 时可以跳过这一行。

```bash
brew tap ruimya/cybermlx https://github.com/ruimya/cybermlx
brew trust ruimya/cybermlx
brew install cybermlx
cybermlx setup qwen
cybermlx serve qwen
```

安装前会显示路径和预计下载量，确认后才开始。命令行省略模型名时默认选择 Inkling。想在终端对话，可运行 `cybermlx chat qwen`。另见[独立安装](docs/getting-started.md)和[发行说明](docs/distribution.md)。

## 接入编辑器

在 ZCode 或兼容客户端中选择 **OpenAI Chat Completions**。同一行的模型 ID 和地址配套使用。客户端强制要求密钥时，可填非空的本地占位符。

| 模型 ID | Base URL | 精度 | 首次下载量 |
|---|---|---|---|
| `Qwen4-35B-A3B-Cyber` | `http://127.0.0.1:18080/v1` | 4-bit | 约 37.4 GB |
| `Inkling-2-Mini-Cyber` | `http://127.0.0.1:18082/v1` | 4/8-bit | 约 18.5 GB |

保持 Qwen 运行，在另一个终端确认流式输出。

```bash
curl -N http://127.0.0.1:18080/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{"model":"Qwen4-35B-A3B-Cyber","messages":[{"role":"user","content":"只回复 OK"}],"stream":true}'
```

**很久才出第一个字？** 编程客户端可能在一句话前附上数千个 token 的指令和工具定义。先精简工具、关闭额外推理。Qwen 的均衡和快速服务预设会缓存一条可复用的输入前缀。参阅[首字延迟与缓存命中](docs/apple-silicon-tuning.md#first-token-latency)和 [CC Switch、ZCode 配置](examples/cc-switch/README.md)。

## 模型如何安装

- **复用已有文件。** 检查固定版本的文件，下载中断后可续传。在 APFS 上，克隆与底座共享未修改的数据块。
- **应用增量。** Qwen 在克隆中替换目标张量。Inkling 保留 4-bit 底座，将 20 组目标张量以 8-bit 精度叠加。
- **校验结果。** 对照内置的 SHA-256 逐项验证。安装成功后自动清理临时增量，指定 `--keep-cache` 可保留。

两个模型的均衡预设都支持最高 64K 上下文。能否用满取决于可用内存和其他应用。测试硬件、负载与测量结果见 [Qwen 报告](docs/benchmarks/qwen4-cyber-m5-pro.md)和 [Inkling 报告](docs/benchmarks/inkling-2-mini-cyber-m5-pro.md)。

## 常用命令

| 用途 | 命令 |
|---|---|
| 查看模型和端口 | `cybermlx models` |
| 检查本机环境 | `cybermlx doctor qwen` |
| 校验转换结果 | `cybermlx verify qwen` |
| 预览启动参数 | `cybermlx serve qwen --dry-run` |
| 预览清理或卸载范围 | `cybermlx clean qwen` · `cybermlx remove qwen` |

[安装与代理](docs/getting-started.md) · [架构](docs/architecture.md) · [清理与卸载](docs/uninstall.md) · [参与开发](CONTRIBUTING.md) · [安全说明](SECURITY.md)

**当前为 Alpha 版本。** 接口没有内置鉴权，请保持本机监听。Cyber 模型对部分敏感请求的拒答较少。仅用于已获授权的工作，限制代理权限，复核重要操作。

CyberMLX 是独立社区项目，采用 [Apache 2.0](LICENSE) 许可。模型和引擎遵循[各自的上游许可](THIRD_PARTY.md)。
