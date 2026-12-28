# Cleanup and uninstall

CyberMLX separates four kinds of data so users can choose exactly what to remove:

| Data | Default action | Reason |
|---|---|---|
| Cyber delta cache, interrupted builds, partial downloads | removed by `clean --yes` | reproducible temporary data |
| Converted Cyber model | preserved | expensive to rebuild |
| Compatible base and DFlash2 draft | preserved | may be shared by other tools |
| Inferrax or Inferrax UI | never removed | separately installed software |

## Temporary cleanup

Preview first, then repeat with confirmation:

```bash
cybermlx clean
cybermlx clean --yes
```

The preview reports logical sizes. APFS-cloned model files may share physical blocks, so deleting a logical 20 GiB tree can release less than 20 GiB of physical space. Do not run cleanup while `setup` or `build` is active; CyberMLX refuses cleanup when it detects an active build lock.

## Remove CyberMLX

The default uninstall removes temporary CyberMLX data and a standalone `~/.local/bin/cybermlx` executable. It preserves every completed model:

```bash
cybermlx uninstall
cybermlx uninstall --yes
```

To remove the generated Cyber model as well:

```bash
cybermlx uninstall --remove-model
cybermlx uninstall --remove-model --yes
```

To also remove the compatible base and DFlash2 draft:

```bash
cybermlx uninstall --remove-shared-models
cybermlx uninstall --remove-shared-models --yes
```

`--remove-shared-models` implies `--remove-model`. Review the preview carefully because the shared models may be useful to Inferrax UI or other MLX tools.

For a Homebrew installation, CyberMLX cleans only the selected data and then prints the package-manager command:

```bash
brew uninstall cybermlx
```

Homebrew intentionally does not remove anything under `~/Models`. A standalone install can alternatively remove only the binary with:

```bash
sh install.sh --uninstall
```
