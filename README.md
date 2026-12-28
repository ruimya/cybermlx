# CyberMLX

CyberMLX is a macOS CLI that downloads, converts, verifies, and runs cybersecurity-tuned MLX models on Apple Silicon.

No Python environment, Go toolchain, or Rust compiler is required. Models stay under `~/Models`, every upstream revision and Cyber tensor hash is pinned, and model-specific performance defaults are selected automatically.

> Alpha software. The built-in Qwen and Inkling recipes have been verified on an M5 Pro. Cyber checkpoints have reduced refusal behavior; use them only for authorized security work.

## Quick start

Install CyberMLX:

```bash
brew tap ruimya/cybermlx https://github.com/ruimya/cybermlx
brew trust ruimya/cybermlx
brew install cybermlx
```

Current Homebrew releases require the one-time `trust` step for every non-official tap. It trusts only this tap URL. If an older Homebrew version does not provide `brew trust`, omit that line.

Then run one guided command:

```bash
cybermlx setup
```

CyberMLX selects the recommended Inkling model, shows the paths and estimated download, and asks before changing anything. When setup finishes:

```bash
cybermlx chat       # terminal chat
# or
cybermlx serve      # OpenAI-compatible API on port 18082
```

That is the complete quality-first flow for a 64 GiB M5 Pro. Choose Qwen explicitly only when throughput is the priority:

```bash
cybermlx setup qwen
cybermlx serve qwen
```

### Standalone installation

If you do not use Homebrew, inspect and run the checksum-verifying installer:

```bash
curl -fsSLo /tmp/cybermlx-install.sh \
  https://raw.githubusercontent.com/ruimya/cybermlx/main/install.sh
less /tmp/cybermlx-install.sh
sh /tmp/cybermlx-install.sh
```

It installs CyberMLX and everything needed to run supported models under `~/.local/bin`. Users need no language runtime, compiler, or separate inference-engine installation.

## Choose a model

Run `cybermlx models` at any time to see aliases, install status, context, and ports.

| Alias | Model | Precision | Clean download | Balanced API | Best for |
|---|---|---:|---:|---:|---|
| `inkling` | Inkling-2-Mini-Cyber | 4-bit base + selected 8-bit Cyber tensors | about 18.5 GB | `18082` | Recommended quality/precision balance on a 64 GiB M5 Pro |
| `qwen` | Qwen4-35B-A3B-Cyber | 4-bit | about 37.4 GB | `18080` | Highest measured throughput and broad compatibility |

Both default to a tested 64K context ceiling with FP16 KV cache. A configured ceiling is not a promise that every workload can fill it: prompt length, concurrent requests, and other applications still consume unified memory.

### Why Inkling is mixed 4/8-bit

Inkling intentionally keeps the compatible base in its efficient mixed 4-bit/NVFP4 form and preserves the 20 Cyber-edited `o_proj` tensor roots at 8-bit. This retains the higher-precision Cyber changes while avoiding the disk, memory, and bandwidth cost of converting the entire model to 8-bit.

CyberMLX does not silently downgrade those edited tensors to 4-bit. It builds a 150.4 MB verified overlay, safely reroutes 60 weight/scale/bias entries, and leaves the original base tensors recoverable inside the APFS clone. On the tested M5 Pro, the balanced configuration successfully started at 64K, used about 19.4 GiB peak physical memory, and produced about 73.7 tok/s in the recorded run.

## What `setup` does

In a terminal, `setup` first prints the complete plan and then asks `Continue with this setup? [y/N]`. Pressing Enter or answering no changes nothing. For scripts and other non-interactive use, add `--yes` explicitly.

Once confirmed, setup:

1. reuses compatible files already present under `~/Models`;
2. resumes missing downloads and verifies Hugging Face LFS SHA-256 or Git blob SHA-1;
3. downloads only the Cyber tensor ranges needed by the selected recipe;
4. APFS-clones the compatible base instead of copying every unchanged block;
5. applies the Qwen in-place delta or the Inkling mixed-precision overlay;
6. verifies every selected tensor against independently embedded SHA-256 values;
7. removes the verified temporary delta cache unless `--keep-cache` is used.

All final paths and estimated network usage are shown before anything changes. Downloads are revision-pinned and resumable.

Use a local proxy when needed:

```bash
cybermlx setup --yes --proxy http://127.0.0.1:7890
```

`HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`, and `HF_TOKEN` are also supported.

## Optimized runtime defaults

`balanced` is the recommended preset. CyberMLX automatically chooses the correct draft format, cache sizes, thinking mode, and port for each model.

| Model / preset | Context | KV cache | DFlash2 | Activation quantization | Other defaults |
|---|---:|---|---|---|---|
| Inkling `balanced` | 64K | FP16 | MXFP8 | auto | medium thinking, 16 GiB expert cache, one prefix-cache entry |
| Inkling `fast` | 32K | FP16 | MXFP8 | auto | thinking off |
| Inkling `quality` | 64K | FP16 | off | off | medium thinking |
| Qwen `balanced` | 64K | FP16 | MXFP4 | auto | thinking off, 20 GiB expert cache |
| Qwen `fast` | 32K | INT8 | MXFP4 | auto | lowest memory pressure |
| Qwen `quality` | 64K | FP16 | off | off | precision comparison |

Inspect the generated launch command without starting a process:

```bash
cybermlx serve inkling --dry-run
```

Override a preset only when you have measured a reason to do so:

```bash
cybermlx serve inkling --preset quality
cybermlx serve qwen --preset fast
```

## Connect local clients

| Model | Base URL | Model ID |
|---|---|---|
| Inkling | `http://127.0.0.1:18082/v1` | `Inkling-2-Mini-Cyber` |
| Qwen | `http://127.0.0.1:18080/v1` | `Qwen4-35B-A3B-Cyber` |

If a local client requires an API key, use any non-empty placeholder. Bind to `127.0.0.1` unless you have separately added authentication and network isolation.

CC Switch examples for DeepSeek Harness and Z Code are in [examples/cc-switch](examples/cc-switch/README.md). CyberMLX does not modify Codex configuration.

## Verify, clean, and remove

Common commands are model-specific and accept either short alias:

```bash
cybermlx verify inkling          # full tensor and overlay verification
cybermlx clean inkling           # preview temporary-data cleanup
cybermlx clean inkling --yes
cybermlx remove inkling          # preview removal of Inkling Cyber only
cybermlx remove inkling --yes    # keep CyberMLX, base, and draft
```

Add `--remove-shared-models` to `remove` only if the compatible base and DFlash2 draft are no longer used elsewhere.

To uninstall CyberMLX, use `brew uninstall cybermlx` or rerun the standalone `install.sh --uninstall`. Both package methods remove every program component they installed while preserving `~/Models`. Model-destructive commands always preview exact paths and logical sizes before requiring `--yes`.

## Requirements

| Requirement | Recommendation |
|---|---|
| Mac | Apple Silicon, macOS 14 or newer |
| Unified memory | 32 GiB minimum; 64 GiB recommended for long context and other applications |
| Free disk | About 25 GB for Inkling or 45 GB for Qwen on a clean setup |

Intel Macs are unsupported because MLX requires Apple Silicon. CyberMLX installs and validates its required program components automatically.

## Build from source

Only contributors need Go 1.23 or newer:

```bash
git clone https://github.com/ruimya/cybermlx.git
cd cybermlx
go test ./...
go build -trimpath -o bin/cybermlx ./cmd/cybermlx
```

The Go module has no third-party package dependencies. Model weights, packaged runtime binaries, client sessions, local configuration, and machine logs are never stored in this repository.

## Safety and provenance

Cyber models may comply with dual-use requests that a general assistant would refuse. Restrict agent permissions, delimit untrusted tool output, do not expose the API directly to untrusted networks, and independently validate consequential findings. Use only on systems and data you are authorized to test.

CyberMLX is an independent community project and is not affiliated with or endorsed by Apple, MLX, Qwen, Inkling, Hugging Face, or the upstream authors. Model and engine licenses remain upstream; see [THIRD_PARTY.md](THIRD_PARTY.md).

## Documentation

- [Getting started](docs/getting-started.md)
- [Apple Silicon tuning](docs/apple-silicon-tuning.md)
- [Architecture and integrity model](docs/architecture.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Cleanup and uninstall](docs/uninstall.md)
- [Release and Homebrew publishing](docs/distribution.md)
- [中文说明](README.zh-CN.md)

CyberMLX itself is licensed under Apache-2.0.
