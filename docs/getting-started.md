# Getting started

## 1. Install CyberMLX

Homebrew installs CyberMLX:

```bash
brew tap ruimya/cybermlx https://github.com/ruimya/cybermlx
brew trust ruimya/cybermlx
brew install cybermlx
```

Current Homebrew releases require the one-time `trust` step for non-official taps. It records only the CyberMLX tap URL. Older Homebrew versions without the `brew trust` command can omit that line.

CyberMLX includes everything needed to run supported models. It has no runtime dependency on Go, Python, or Rust and requires no separate compiler or inference-engine installation.

## 2. Run guided setup

```bash
cybermlx setup
```

This is the only command required after installation. CyberMLX selects the recommended Inkling model, prints the model location and estimated download, then asks for confirmation. Pressing Enter at the `[y/N]` prompt cancels without changing files.

For automation, skip the prompt explicitly:

```bash
cybermlx setup --yes
```

Choose Qwen only when higher throughput matters more than the recommended quality/precision balance:

```bash
cybermlx setup qwen
```

Use `cybermlx models` to compare supported options. `cybermlx doctor` is a troubleshooting command rather than a required onboarding step.

On a clean machine, Inkling downloads about 18.5 GB and Qwen about 37.4 GB. Downloads resume after interruption, every source file or range is verified, and temporary Cyber ranges are removed after the final full check.

Use a proxy if needed:

```bash
cybermlx setup --proxy http://127.0.0.1:7890
```

For a non-interactive setup through a proxy:

```bash
cybermlx setup --yes --proxy http://127.0.0.1:7890
```

For an external model root:

```bash
cybermlx setup --models-root /Volumes/FastSSD/Models
```

Use the same `--models-root` on later commands.

## 3. Chat or start the local API

For a terminal chat:

```bash
cybermlx chat
```

For an OpenAI-compatible API:

```bash
cybermlx serve
```

The default `balanced` preset selects 64K, FP16 KV cache, MXFP8 DFlash2, medium thinking, a 16 GiB expert cache, and one prefix-cache entry for Inkling.

Connect with:

- Base URL: `http://127.0.0.1:18082/v1`
- Model ID: `Inkling-2-Mini-Cyber`
- API key: any non-empty placeholder if the client requires one

For Qwen:

```bash
cybermlx serve qwen
```

- Base URL: `http://127.0.0.1:18080/v1`
- Model ID: `Qwen4-35B-A3B-Cyber`

To inspect without launching:

```bash
cybermlx serve inkling --dry-run
```

If setup or startup reports a missing prerequisite, run:

```bash
cybermlx doctor
```

JSON diagnostics are available with `cybermlx doctor --json`.

## 4. Verify or remove later

```bash
cybermlx verify inkling
cybermlx clean inkling
cybermlx remove inkling
```

`clean` and `remove` are previews until `--yes` is supplied. `remove` keeps CyberMLX, the compatible base, and the DFlash2 draft by default.

## Standalone installation

For a CLI installation without Homebrew, download and inspect the installer before running it.

```bash
curl -fsSLo /tmp/cybermlx-install.sh \
  https://raw.githubusercontent.com/ruimya/cybermlx/main/install.sh
less /tmp/cybermlx-install.sh
sh /tmp/cybermlx-install.sh
```

The installer verifies the package checksum and installs the CLI and engine under `~/.local/bin`. For the optional app, see [macOS](../macOS/README.md).
