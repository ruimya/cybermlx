# CyberMLX

CyberMLX 是一个面向 Apple Silicon 的单文件 macOS 工具，用于准备、转换、校验和运行网络安全 MLX 模型。

普通用户不需要 Python、虚拟环境或 Go 开发环境。内置 Qwen4 Cyber recipe 只下载发生变化的 Cyber 张量区间，将其写入兼容底座的 APFS 克隆，并用独立固定的 SHA-256 校验全部 252 个量化条目。

## 环境要求

| 项目 | 建议 |
|---|---|
| Mac | Apple Silicon，macOS 14 或更新版本 |
| 统一内存 | 最低 32 GiB；长上下文推荐 64 GiB |
| 可用磁盘 | 全新安装至少预留 50 GB |
| 推理引擎 | 免编译的 [Inferrax UI](https://github.com/fellowgeek/inferrax-ui)，或性能更好的 [Inferrax](https://github.com/erfanzar/inferrax) 0.1.1+ |

MLX 不支持 Intel Mac，因此 CyberMLX 也只发布 arm64 版本。

## 安装

推荐通过 Homebrew 安装和升级。Tap Formula 只安装一个 arm64 可执行文件，不依赖 Python、Go 或 Rust：

```bash
brew install ruimya/tap/cybermlx
```

不使用 Homebrew 时，可以使用带校验的独立安装脚本：

```bash
curl -fsSLo /tmp/cybermlx-install.sh \
  https://raw.githubusercontent.com/ruimya/cybermlx/main/install.sh
less /tmp/cybermlx-install.sh
sh /tmp/cybermlx-install.sh
```

独立安装脚本会验证 release SHA-256 和代码签名，再将可执行文件安装到 `~/.local/bin/cybermlx`。

## 第一次使用

不想安装 Rust 时，直接安装 Inferrax UI，CyberMLX 会自动找到其中自带的引擎。追求最新性能时，可将 Inferrax 0.1.1+ 放在 `~/Models/Inferrax/inferrax`、`PATH` 中，或传入 `--inferrax /实际路径/inferrax`。两者同时存在时优先使用独立新版。

然后执行：

```bash
cybermlx doctor
cybermlx setup
cybermlx setup --yes
cybermlx serve --preset balanced
```

不带 `--yes` 的 `setup` 永远不会修改文件，只展示路径、预计下载量和执行步骤。`setup --yes` 会自动：

1. 复用 `~/Models` 中已有且兼容的文件；
2. 缺失时断点下载固定 revision 的底座和 DFlash2；
3. 校验 Hugging Face LFS SHA-256 或 Git blob SHA-1；
4. 只下载约 4.38 GB Cyber 差异张量；
5. 用 APFS 克隆底座，替换 84 个张量根、252 个量化条目；
6. 对最终 4.38 GB 替换数据做完整 SHA-256 复验。
7. 校验成功后自动清理差异缓存；需要保留时使用 `--keep-cache`。

底座、DFlash2 和 Cyber 模型都由 CyberMLX 自动下载并校验。Inferrax 保持独立安装：缺失时，`cybermlx doctor` 会给出无需编译的 Inferrax UI 下载地址和逐步操作；高级用户也可以指定新版独立引擎。

使用本地代理：

```bash
cybermlx setup --yes --proxy http://127.0.0.1:7890
```

## 日常命令

```bash
cybermlx doctor
cybermlx verify
cybermlx serve --preset balanced
cybermlx chat --preset balanced
cybermlx bench --profile quick
cybermlx clean
```

运行预设：

- `balanced`：64K、FP16 KV Cache、DFlash2，推荐默认值。
- `fast`：32K、INT8 KV Cache、DFlash2，优先降低内存压力。
- `quality`：64K、FP16 KV Cache，关闭推测和激活量化，用于精度对照。

## 清理与卸载

所有删除操作都会先显示准确路径与逻辑大小；不加 `--yes` 就不会修改文件：

```bash
cybermlx clean                 # 预览临时缓存清理
cybermlx clean --yes
cybermlx uninstall             # 预览卸载，默认保留全部模型
cybermlx uninstall --remove-model
cybermlx uninstall --remove-model --yes
```

`--remove-shared-models` 会进一步删除可能被其他工具复用的兼容底座和 DFlash2，并自动包含 `--remove-model`。Inferrax 是独立安装的软件，CyberMLX 永远不会替用户删除它。Homebrew 安装最终由 `brew uninstall cybermlx` 删除程序；独立安装也可以执行 `sh install.sh --uninstall`。

项目不上传模型权重、Inferrax 二进制、客户端会话、私有配置或本机日志。Cyber 模型刻意降低了拒答倾向，只应用于获得授权的安全工作，并对重要结论进行独立验证。

详细说明见：[快速上手](docs/getting-started.md)、[清理与卸载](docs/uninstall.md)、[故障排查](docs/troubleshooting.md)、[架构](docs/architecture.md)和[发布流程](docs/distribution.md)。
