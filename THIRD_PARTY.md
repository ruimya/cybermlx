# Third-party provenance

CyberMLX does not redistribute the following model weights or inference binaries.

| Component | Pinned source | License / terms |
|---|---|---|
| Qwen4-35B-A3B-Cyber MLX 4-bit | `sergiogmn/Qwen4-35B-A3B-Cyber-MLX-4bit@05e94f8e6190eb1eedd5fb60ae1964e1be3b0ef5` | Apache-2.0 according to its model card |
| Inferrax-compatible Qwen4 base | `lmstudio-community/Qwen4-35B-A3B-MLX-4bit@6a3a6ed7b4200b658fb10b690d869272e93cb598` | Consult the pinned upstream repository |
| Qwen4 DFlash2 draft | `RadixArk/Qwen4-35B-A3B-Dflash2@162f0a55c9d0649a91eaf7d4514df15f6c5c95c8` | Apache-2.0 according to its repository |
| Inferrax | Separately installed local executable | MIT according to its upstream repository; consult the installed version |
| Apple MLX | Separately installed dependency of compatible runtimes | MIT according to its upstream repository |

Users are responsible for reviewing the terms applicable to every separately downloaded model and runtime. A recipe pin is provenance metadata, not a redistribution grant.

The CyberMLX executable itself uses only the Go standard library and embeds no third-party source package.
