# Troubleshooting

Start with:

```bash
cybermlx doctor
```

## `cybermlx: command not found`

Add the default install directory to your shell path:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

## Inferrax is missing

Run `cybermlx doctor` for the current paths and fixes. The no-compiler route is:

1. Download Inferrax UI from `https://github.com/fellowgeek/inferrax-ui/releases/latest`.
2. Move `Inferrax UI.app` to `/Applications`.
3. Run `cybermlx doctor` again.

Alternatively, install Inferrax 0.1.1+ from `https://github.com/erfanzar/inferrax`. A standalone binary can live at `~/Models/Inferrax/inferrax` or be selected with `--inferrax /path/to/inferrax`.

Inferrax UI 0.1.0 supports the `balanced` and `quality` presets. The `fast` preset uses INT8 KV cache and therefore requires Inferrax 0.1.1 or newer.

## Download interruption

Run the same `cybermlx setup --yes` command again. Verified files are reused and partial downloads resume. To use a local proxy:

```bash
cybermlx setup --yes --proxy http://127.0.0.1:7890
```

Private or gated repositories can use `HF_TOKEN`; the token is stripped when a download redirects to another host.

## A `.building` directory remains

CyberMLX intentionally does not delete interrupted conversion output automatically. Preview and remove temporary data safely with `cybermlx clean`, then `cybermlx clean --yes`. A completed output is preserved.

## Homebrew uninstall left models behind

This is intentional: Homebrew owns the executable, not user data under `~/Models`. Reinstall the binary if necessary, run `cybermlx uninstall --remove-model` to preview, then repeat with `--yes`. Add `--remove-shared-models` only when the compatible base and DFlash2 are no longer used elsewhere.

## Memory pressure at long context

Use `--preset fast` for 32K context and INT8 KV cache. Keep concurrency at one unless measurements on the target Mac justify more.
