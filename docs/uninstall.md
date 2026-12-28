# Cleanup, model removal, and uninstall

CyberMLX separates model data from package-managed executables:

| Action | Removes | Preserves by default |
|---|---|---|
| `cybermlx clean <model>` | temporary ranges, interrupted build, partial downloads | every completed model, base, draft, tools |
| `cybermlx remove <model>` | selected Cyber model and its temporary data | compatible base, draft, CyberMLX program files |
| package uninstall | all managed CyberMLX program files | everything under `~/Models` |

Model cleanup and removal are previews until `--yes` is supplied. The preview reports exact paths and logical sizes.

## Clean temporary data

```bash
cybermlx clean inkling
cybermlx clean inkling --yes

cybermlx clean qwen
cybermlx clean qwen --yes
```

CyberMLX refuses confirmed cleanup while the selected recipe has an active build lock.

## Remove one generated model

```bash
cybermlx remove inkling
cybermlx remove inkling --yes
```

The compatible base and DFlash2 draft remain available for other MLX tools or a fast rebuild.

To remove those shared inputs too:

```bash
cybermlx remove inkling --remove-shared-models
cybermlx remove inkling --remove-shared-models --yes
```

Review this preview carefully. Qwen and Inkling currently use separate bases and drafts, but another local tool may still depend on them.

## Uninstall the package

For Homebrew:

```bash
brew uninstall cybermlx
```

For the standalone installer:

```bash
sh install.sh --uninstall
```

The standalone installer records the SHA-256 of each managed program component. Uninstall removes a component only when the current file still matches the managed hash. A user-modified file is preserved, and any pre-existing file replaced during installation is restored.

Neither method removes `~/Models`. Run the desired `cybermlx remove` commands before uninstalling the package if model space should also be reclaimed.

## APFS size notes

The preview reports logical size. Converted models use APFS clones when supported, so unchanged blocks may be shared with the compatible base. Deleting a logical 20 GiB tree may release much less physical space. Conversely, deleting the base can release less than its apparent size while a Cyber clone still references shared blocks.
