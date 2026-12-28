# CyberMLX

CyberMLX 是一个面向 Apple Silicon 的 macOS 命令行工具，可自动下载、转换、校验并运行网络安全 MLX 模型。

普通用户不需要 Python、虚拟环境、Go 或 Rust。所有模型统一放在 `~/Models`，上游版本和 Cyber 张量哈希均已固定，启动时会自动选择适合模型的性能参数。

> 当前为 Alpha 版本。内置的 Qwen 与 Inkling recipe 已在 M5 Pro 上完成验证。Cyber 模型降低了拒答倾向，只能用于已获授权的安全工作。

## 三分钟开始

安装 CyberMLX：

```bash
brew tap ruimya/cybermlx https://github.com/ruimya/cybermlx
brew trust ruimya/cybermlx
brew install cybermlx
```

当前 Homebrew 对所有非官方 tap 都要求执行一次 `trust`；它只信任这个 tap 地址。如果旧版 Homebrew 没有 `brew trust` 命令，省略这一行即可。

然后只需执行一个引导命令：

```bash
cybermlx setup
```

CyberMLX 会自动选择推荐的 Inkling，显示模型路径和预计下载量，并在修改前询问确认。完成后：

```bash
cybermlx chat       # 终端对话
# 或
cybermlx serve      # 在 18082 端口启动兼容 OpenAI 的 API
```

这就是适合 64 GiB M5 Pro、优先质量与精度平衡的完整流程。只有优先吞吐时才显式选择 Qwen：

```bash
cybermlx setup qwen
cybermlx serve qwen
```

### 不使用 Homebrew

可以先检查再运行带校验的独立安装脚本：

```bash
curl -fsSLo /tmp/cybermlx-install.sh \
  https://raw.githubusercontent.com/ruimya/cybermlx/main/install.sh
less /tmp/cybermlx-install.sh
sh /tmp/cybermlx-install.sh
```

它会把 CyberMLX 及运行模型所需的组件安装到 `~/.local/bin`。普通用户无需语言运行时、编译器或另行安装推理引擎。

## 如何选择模型

随时运行 `cybermlx models`，即可查看模型别名、安装状态、默认上下文和端口。

| 别名 | 模型 | 精度 | 全新下载量 | 默认端口 | 适用场景 |
|---|---|---:|---:|---:|---|
| `inkling` | Inkling-2-Mini-Cyber | 4-bit 底座 + 部分 8-bit Cyber 张量 | 约 18.5 GB | `18082` | 64 GiB M5 Pro 上推荐的质量/精度平衡方案 |
| `qwen` | Qwen4-35B-A3B-Cyber | 4-bit | 约 37.4 GB | `18080` | 本机实测吞吐最高、兼容性成熟 |

两者的 `balanced` 都使用实际启动验证过的 64K 上下文上限和 FP16 KV Cache。64K 是可配置上限，不代表任何并发和负载都一定能填满；长提示、并发请求和其他应用仍会占用统一内存。

### 为什么 Inkling 采用混合 4/8-bit

Inkling 会保留高效的 4-bit/NVFP4 兼容底座，同时把 20 个经过 Cyber 编辑的 `o_proj` 张量根保持为 8-bit。这样既保留 Cyber 修改的较高精度，又避免把整个模型改成 8-bit 所带来的磁盘、内存和带宽开销。

CyberMLX 不会偷偷把这些 Cyber 张量降回 4-bit。它会生成一个经过完整校验的 150.4 MB overlay，安全重定向 60 个 weight/scale/bias 条目，并在 APFS 克隆中保留原底座张量。M5 Pro 实测中，`balanced` 成功以 64K 启动，峰值物理内存约 19.4 GiB，记录到的生成速度约 73.7 tok/s。

因此，不建议仅为了“数字更大”而把普通 Inkling 底座整体换成 8-bit；当前混合精度方案更适合本机。

## `setup` 会做什么

在交互式终端中，`setup` 会先展示完整计划，再询问 `Continue with this setup? [y/N]`。直接回车或回答否不会修改任何文件。脚本及其他非交互场景必须显式添加 `--yes`。

确认后，`setup` 会：

1. 自动复用 `~/Models` 下已有且兼容的文件；
2. 断点续传缺失文件，并校验 Hugging Face LFS SHA-256 或 Git blob SHA-1；
3. 只下载所选 recipe 真正需要的 Cyber 张量区间；
4. 使用 APFS clone 复用未修改的数据块；
5. 对 Qwen 执行原位差异替换，或为 Inkling 构建混合精度 overlay；
6. 用内置的独立 SHA-256 校验每个 Cyber 张量；
7. 成功后自动清理临时差异缓存，除非指定 `--keep-cache`。

在任何修改发生前，CyberMLX 都会显示最终路径、预计下载量和完整步骤。下载固定到明确 revision，并支持续传。

需要本地代理时：

```bash
cybermlx setup --yes --proxy http://127.0.0.1:7890
```

同时支持 `HTTP_PROXY`、`HTTPS_PROXY`、`ALL_PROXY` 和 `HF_TOKEN`。

## 自动性能优化

`balanced` 是推荐默认值。CyberMLX 会根据模型自动选择 DFlash2 格式、缓存、thinking 和端口，不需要用户理解底层参数。

| 模型 / 预设 | 上下文 | KV Cache | DFlash2 | 激活量化 | 其他默认值 |
|---|---:|---|---|---|---|
| Inkling `balanced` | 64K | FP16 | MXFP8 | auto | medium thinking、16 GiB expert cache、1 个 prefix cache |
| Inkling `fast` | 32K | FP16 | MXFP8 | auto | thinking off |
| Inkling `quality` | 64K | FP16 | 关闭 | 关闭 | medium thinking |
| Qwen `balanced` | 64K | FP16 | MXFP4 | auto | thinking off、20 GiB expert cache |
| Qwen `fast` | 32K | INT8 | MXFP4 | auto | 内存压力最低 |
| Qwen `quality` | 64K | FP16 | 关闭 | 关闭 | 用于精度对照 |

可以先查看最终启动命令，不启动进程：

```bash
cybermlx serve inkling --dry-run
```

确有测试依据时再切换预设：

```bash
cybermlx serve inkling --preset quality
cybermlx serve qwen --preset fast
```

## 连接本地客户端

| 模型 | Base URL | Model ID |
|---|---|---|
| Inkling | `http://127.0.0.1:18082/v1` | `Inkling-2-Mini-Cyber` |
| Qwen | `http://127.0.0.1:18080/v1` | `Qwen4-35B-A3B-Cyber` |

若客户端强制要求 API key，填写任意非空的本地占位符即可。除非已经单独增加鉴权与网络隔离，否则应保持绑定 `127.0.0.1`。

[CC Switch 示例](examples/cc-switch/README.md)覆盖 DeepSeek Harness 与 Z Code。CyberMLX 不会修改 Codex 配置。

## 校验、清理和删除

所有日常命令都可指定模型别名：

```bash
cybermlx verify inkling          # 完整校验张量、overlay 和索引
cybermlx clean inkling           # 预览临时数据清理
cybermlx clean inkling --yes
cybermlx remove inkling          # 预览删除 Inkling Cyber 模型
cybermlx remove inkling --yes    # 保留工具、底座和 draft
```

只有在确认兼容底座和 DFlash2 不再被其他工具使用时，才给 `remove` 增加 `--remove-shared-models`。

卸载工具请使用 `brew uninstall cybermlx`，或重新运行独立安装脚本并加 `--uninstall`。两种包管理方式都会删除其安装的全部程序组件，同时保留 `~/Models`。所有涉及模型的删除命令都会先展示准确路径和逻辑大小，必须显式添加 `--yes`。

## 环境要求

| 项目 | 建议 |
|---|---|
| Mac | Apple Silicon，macOS 14 或更新版本 |
| 统一内存 | 最低 32 GiB；长上下文和多应用环境推荐 64 GiB |
| 可用磁盘 | 全新安装 Inkling 约 25 GB，Qwen 约 45 GB |

Intel Mac 不受支持，因为 MLX 依赖 Apple Silicon。CyberMLX 会自动安装并校验所需的程序组件。

## 从源码构建

只有贡献者才需要 Go 1.23 或更新版本：

```bash
git clone https://github.com/ruimya/cybermlx.git
cd cybermlx
go test ./...
go build -trimpath -o bin/cybermlx ./cmd/cybermlx
```

Go 模块不依赖任何第三方包。本仓库不会保存模型权重、打包的运行组件、客户端会话、本地配置或机器日志。

## 安全与来源

Cyber 模型可能会回答普通助手拒绝的双用途问题。请限制 agent 权限、明确隔离不可信工具输出，不要把 API 直接暴露给不可信网络，并独立核验重要结论。只能对已获授权的系统和数据使用。

CyberMLX 是独立社区项目，与 Apple、MLX、Qwen、Inkling、Hugging Face 及上游作者不存在隶属或背书关系。模型和引擎继续遵循各自上游许可，详见 [THIRD_PARTY.md](THIRD_PARTY.md)。

详细文档：

- [快速上手](docs/getting-started.md)
- [Apple Silicon 调优](docs/apple-silicon-tuning.md)
- [架构与完整性](docs/architecture.md)
- [故障排查](docs/troubleshooting.md)
- [清理与卸载](docs/uninstall.md)
- [发布与 Homebrew](docs/distribution.md)
- [English README](README.md)

CyberMLX 本身使用 Apache-2.0 许可证。
