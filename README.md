<p align="center"><img src="docs/images/icon.png" alt="" width="96"></p>
<h1 align="center">CyberMLX</h1>
<p align="center"><strong>Run Qwen and Inkling on Apple Silicon. Give your editor a local API.</strong></p>
<p align="center">
  <a href="README.zh-CN.md">简体中文</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="macOS/README.md">Menu bar app</a> ·
  <a href="docs/apple-silicon-tuning.md">Tuning</a> ·
  <a href="docs/troubleshooting.md">Troubleshooting</a>
</p>

<p align="center"><img src="docs/images/tray-en.png" width="598" alt="CyberMLX on macOS with Qwen selected, an Inkling download button, the Local API switch and three inference presets"></p>

CyberMLX turns a compatible MLX base into a verified Cyber checkpoint. It downloads the tensor ranges that changed, reuses local files and serves an OpenAI-compatible API on your Mac. Choose a model from the menu bar or script the same workflow from the terminal.

## Quick start

Start with an Apple Silicon Mac, 32 GiB of unified memory and about 45 GB free for Qwen. The menu bar app and CLI share `~/Models`. Run one server per port.

### Menu bar · macOS 15+

1. Sign in to GitHub and open a [successful main build](https://github.com/ruimya/cybermlx/actions/workflows/ci.yml?query=branch%3Amain+status%3Asuccess). Under **Artifacts**, download **CyberMLX-arm64** and unzip it.
2. Open the DMG and drag **CyberMLX** to **Applications**. The engine is included. This test build has an ad hoc signature and no Apple notarization. macOS may block first launch. See [verification and source builds](macOS/README.md#install).
3. Open CyberMLX and click the stacked layers in the menu bar. Choose **Qwen** and confirm the download. Turn on **Local API**, wait for **In use**, then click **Copy base URL**. Right-click the model for its ID.

### CLI · Homebrew

Homebrew installs the CLI and inference engine. Review the tap before trusting it. Older Homebrew versions without `brew trust` can skip that line.

```bash
brew tap ruimya/cybermlx https://github.com/ruimya/cybermlx
brew trust ruimya/cybermlx
brew install cybermlx
cybermlx setup qwen
cybermlx serve qwen
```

Setup previews paths and download size before asking for confirmation. The CLI defaults to Inkling when you omit the model. For a terminal session, use `cybermlx chat qwen`. See [standalone installation](docs/getting-started.md) and [distribution](docs/distribution.md) for alternatives and runtime compatibility.

## Connect your editor

Choose **OpenAI Chat Completions** in ZCode or another compatible client. Copy both values from the same row. Use a local placeholder only if your client requires an API key.

| Model ID | Base URL | Weights | Clean download |
|---|---|---|---|
| `Qwen4-35B-A3B-Cyber` | `http://127.0.0.1:18080/v1` | 4-bit | ~37.4 GB |
| `Inkling-2-Mini-Cyber` | `http://127.0.0.1:18082/v1` | 4/8-bit | ~18.5 GB |

Test the first streamed response in a second terminal while Qwen is running.

```bash
curl -N http://127.0.0.1:18080/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{"model":"Qwen4-35B-A3B-Cyber","messages":[{"role":"user","content":"Reply with OK."}],"stream":true}'
```

**Waiting for the first token?** Coding clients can attach thousands of tokens of instructions and tool definitions to a short question. Start with fewer tools and reasoning off. Qwen's balanced and fast server presets keep one reusable prompt prefix. [Check cache hits and first-token latency](docs/apple-silicon-tuning.md#first-token-latency) or see the [CC Switch and ZCode settings](examples/cc-switch/README.md).

## What happens on disk

- **Resume downloads.** The installer checks pinned file revisions and reuses verified files. On APFS, cloning shares unchanged blocks with the base model.
- **Apply the delta.** Qwen updates selected tensors in the clone. Inkling overlays 20 selected tensor roots at 8-bit while keeping a 4-bit base.
- **Verify the result.** Embedded SHA-256 values cover the selected tensors. Successful setup clears temporary ranges unless you request `--keep-cache`.

Both balanced presets allow up to 64K context. Available memory and active applications determine how much you can use. See [Qwen measurements](docs/benchmarks/qwen4-cyber-m5-pro.md) and [Inkling measurements](docs/benchmarks/inkling-2-mini-cyber-m5-pro.md) for the test hardware and workloads.

## Everyday commands

| Goal | Command |
|---|---|
| See installed models and ports | `cybermlx models` |
| Check local dependencies | `cybermlx doctor qwen` |
| Verify converted tensors | `cybermlx verify qwen` |
| Inspect launch flags | `cybermlx serve qwen --dry-run` |
| Preview cleanup or removal | `cybermlx clean qwen` · `cybermlx remove qwen` |

[Setup and proxies](docs/getting-started.md) · [Architecture](docs/architecture.md) · [Cleanup](docs/uninstall.md) · [Build and contribute](CONTRIBUTING.md) · [Security](SECURITY.md)

**Alpha software.** The local API has no built-in authentication. Keep it on loopback. These security-tuned models have reduced refusal behavior. Use them only for authorized work, restrict agent permissions and review consequential actions.

CyberMLX is an independent project licensed under [Apache 2.0](LICENSE). Models and engines retain their [upstream licenses](THIRD_PARTY.md).
