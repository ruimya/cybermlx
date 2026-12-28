# CyberMLX

CyberMLX is a single-file macOS CLI that prepares, converts, verifies, and runs cybersecurity-tuned MLX models on Apple Silicon.

It does not require Python, a virtual environment, or a local Go toolchain. The built-in Qwen4 Cyber recipe downloads only the changed Cyber tensor ranges, patches them into an APFS clone of a compatible base model, and verifies all 252 quantized entries against independently pinned SHA-256 values.

> **Status:** v0.2 alpha. The Qwen4-35B-A3B-Cyber 4-bit recipe is stable. 6-bit and 8-bit variants remain unpublished until they pass the same end-to-end checks.

## Requirements

| Requirement | Recommendation |
|---|---|
| Mac | Apple Silicon, macOS 14 or newer |
| Unified memory | 32 GiB minimum; 64 GiB recommended for long contexts |
| Free disk | At least 50 GB for a clean setup |
| Inference engine | Prebuilt [Inferrax UI](https://github.com/fellowgeek/inferrax-ui), or [Inferrax](https://github.com/erfanzar/inferrax) 0.1.1+ for best performance |

Intel Macs are not supported because MLX requires Apple Silicon.

## Install

Homebrew is the recommended installation and upgrade path. The tap formula installs one arm64 binary with no language-runtime dependencies:

```bash
brew install ruimya/tap/cybermlx
```

For a standalone installation without Homebrew, use the checksum-verifying installer:

```bash
curl -fsSLo /tmp/cybermlx-install.sh \
  https://raw.githubusercontent.com/ruimya/cybermlx/main/install.sh
less /tmp/cybermlx-install.sh
sh /tmp/cybermlx-install.sh
```

The standalone installer verifies the release SHA-256 and code signature before copying `cybermlx` to `~/.local/bin`. You can override the destination with `CYBERMLX_INSTALL_DIR`.

## First run

For a no-compiler setup, install Inferrax UI; CyberMLX automatically finds its bundled engine. For the newest performance features, install Inferrax 0.1.1+ at `~/Models/Inferrax/inferrax`, on `PATH`, or pass `--inferrax /path/to/inferrax`. The standalone engine is preferred when both are present.

Then run:

```bash
cybermlx doctor
cybermlx setup
cybermlx setup --yes
cybermlx serve --preset balanced
```

`setup` without `--yes` is always read-only. It prints the exact model locations, required downloads, and planned operations. `setup --yes`:

1. reuses existing compatible files under `~/Models`;
2. downloads the pinned base and DFlash2 draft when missing;
3. resumes interrupted downloads and verifies upstream checksums;
4. downloads roughly 4.38 GB of Cyber tensor ranges instead of the full BF16 checkpoint;
5. APFS-clones the base, patches exactly 84 roots / 252 entries, and atomically publishes the result;
6. performs a complete 4.38 GB tensor SHA-256 verification.
7. removes the verified delta cache unless `--keep-cache` is requested.

CyberMLX automatically installs and verifies the pinned base, draft, and Cyber model data. Inferrax is deliberately separate: `cybermlx doctor` gives a direct no-compiler Inferrax UI download path when it is missing, while advanced users can supply a newer standalone engine.

Standard proxy environment variables work. An explicit local proxy is also supported:

```bash
cybermlx setup --yes --proxy http://127.0.0.1:7890
```

## Everyday commands

```bash
cybermlx doctor
cybermlx verify
cybermlx serve --preset balanced
cybermlx chat --preset balanced
cybermlx bench --profile quick
cybermlx clean
```

Runtime presets:

| Preset | Context | KV cache | DFlash2 | Activation quantization | Purpose |
|---|---:|---|---|---|---|
| `balanced` | 64K | FP16 | on | auto | Recommended default |
| `fast` | 32K | INT8 | on | auto | Lower memory pressure |
| `quality` | 64K | FP16 | off | off | Precision comparisons |

Inspect the exact Inferrax command without launching it:

```bash
cybermlx serve --preset balanced --dry-run
```

## Cleanup and uninstall

Every destructive command previews exact paths and logical sizes first. Nothing is removed without `--yes`.

```bash
cybermlx clean                 # preview temporary cache cleanup
cybermlx clean --yes
cybermlx uninstall             # preview tool/cache removal; preserve all models
cybermlx uninstall --remove-model
cybermlx uninstall --remove-model --yes
```

`--remove-shared-models` additionally removes the compatible base and DFlash2 draft and therefore implies `--remove-model`. Inferrax is separately installed and is never removed. A Homebrew installation delegates the final binary removal to `brew uninstall cybermlx`; standalone installations can also use `sh install.sh --uninstall`.

## Build from source

Only contributors need Go 1.23 or newer:

```bash
git clone https://github.com/ruimya/cybermlx.git
cd cybermlx
go test ./...
go build -trimpath -o bin/cybermlx ./cmd/cybermlx
```

The project has no third-party Go module dependencies. Model weights, Inferrax binaries, client sessions, and machine logs are never stored in this repository.

## Safety scope

The Cyber checkpoint intentionally has reduced refusal behavior. Use it only for authorized security work. Do not expose it directly to untrusted users. Delimit untrusted tool output, restrict agent permissions, and independently validate consequential findings.

CyberMLX is an independent community project and is not affiliated with or endorsed by Qwen, Apple MLX, Inferrax, Hugging Face, or the upstream checkpoint authors.

## Documentation

- [Getting started](docs/getting-started.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Cleanup and uninstall](docs/uninstall.md)
- [Architecture and integrity model](docs/architecture.md)
- [Apple Silicon tuning](docs/apple-silicon-tuning.md)
- [Release and Homebrew publishing](docs/distribution.md)

CyberMLX code is licensed under Apache-2.0. Models and inference engines retain their own upstream licenses; see [THIRD_PARTY.md](THIRD_PARTY.md).
