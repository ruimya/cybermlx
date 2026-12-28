# Troubleshooting

Start with:

```bash
cybermlx models
cybermlx doctor inkling
```

## `cybermlx: command not found`

Add the default install directory to your shell path:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

## A required program component is missing

Run `cybermlx doctor inkling` for a concrete fix. All required components are included with CyberMLX, so no local compilation is needed:

```bash
brew reinstall ruimya/tap/cybermlx
```

For a standalone install, rerun the CyberMLX installer. It verifies the release archive and restores every managed program component. Models under `~/Models` are not changed.

## Download interruption

Run the same setup command again. Verified files are reused and partial downloads resume. For Inkling with a local proxy:

```bash
cybermlx setup inkling --yes --proxy http://127.0.0.1:7890
```

Private or gated repositories can use `HF_TOKEN`; the token is stripped when a download redirects to another host.

## A `.building` directory remains

CyberMLX intentionally does not delete interrupted conversion output automatically. Preview and remove temporary data safely with `cybermlx clean inkling`, then repeat with `--yes`. A completed output is preserved.

## `unknown recipe` or the wrong model starts

Use the short alias immediately after the command:

```bash
cybermlx serve inkling
cybermlx serve qwen
```

Omitting the alias selects Inkling. `--recipe inkling` is also supported.

## Inkling overlay verification fails

Run a complete check:

```bash
cybermlx verify inkling
```

Do not manually edit `config.json`, `hf_quant_config.json`, `CYBER_SPLICE_MANIFEST.json`, `model.safetensors.index.json`, or `model-cyber-overlay.safetensors`. If any pinned file is damaged, preview `cybermlx remove inkling`, confirm it with `--yes`, and rerun setup. The compatible base and DFlash2 are preserved by default.

## Homebrew uninstall left models behind

This is intentional: Homebrew owns the executable, not user data under `~/Models`. To remove one generated model while retaining the tool, use `cybermlx remove inkling`, review the preview, and repeat with `--yes`. Add `--remove-shared-models` only when its compatible base and DFlash2 are no longer used elsewhere.

## Memory pressure at long context

Use `--preset fast` for 32K context. Qwen fast uses INT8 KV; Inkling fast deliberately keeps FP16 KV. Keep concurrency at one unless measurements on the target Mac justify more.

## Port already in use

Inkling defaults to 18082 and Qwen to 18080. Override the local port when necessary:

```bash
cybermlx serve inkling --port 18083
```
