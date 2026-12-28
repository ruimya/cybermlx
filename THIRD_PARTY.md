# Third-party provenance

CyberMLX does not redistribute model weights. Release archives do include the separately licensed Inferrax executable listed below.

| Component | Pinned source | License / terms |
|---|---|---|
| Qwen4-35B-A3B-Cyber MLX 4-bit | `sergiogmn/Qwen4-35B-A3B-Cyber-MLX-4bit@05e94f8e6190eb1eedd5fb60ae1964e1be3b0ef5` | Apache-2.0 according to its model card |
| Inferrax-compatible Qwen4 base | `lmstudio-community/Qwen4-35B-A3B-MLX-4bit@6a3a6ed7b4200b658fb10b690d869272e93cb598` | Consult the pinned upstream repository |
| Qwen4 DFlash2 draft | `RadixArk/Qwen4-35B-A3B-Dflash2@162f0a55c9d0649a91eaf7d4514df15f6c5c95c8` | Apache-2.0 according to its repository |
| Inkling Cyber MLX conversion source | `0xroyce/Inkling-2-Mini-Cyber-MLX-4bit@41732f51e315c1572002a3d3d2b7954a353bbb67` | Consult the pinned upstream repository and its model card |
| Inkling Cyber LoRA provenance | `sergiogmn/Inkling-2-Mini-Cyber-LoRA@b16b94397a8a44ba65c8695568fcac12e81ca1df` | Consult the pinned upstream repository and base-model terms |
| Inferrax-compatible Inkling base | `lmstudio-community/Inkling-2-Mini-MLX-4bit@af9152e595415dd13dce300f88fcadbc845fb659` | Consult the pinned upstream repository and original Inkling terms |
| Inkling DFlash2 draft | `incoai/Inkling-2-Mini-DFlash2@4f9088ea66c21f2b99ed657d1941c306b03e84d2` | Consult the pinned upstream repository and base-model terms |
| Inferrax runtime | `erfanzar/inferrax@122c14fdf2414d1f97b5277ca21e477320c1ff1d` (v0.1.1) | MIT; compiled into a separate release executable, with its license included |
| Apple MLX | Separately installed dependency of compatible runtimes | MIT according to its upstream repository |

Users are responsible for reviewing the terms applicable to every separately downloaded model and runtime. A recipe pin is provenance metadata, not a redistribution grant.

The CyberMLX executable itself uses only the Go standard library and embeds no third-party source package or Inferrax binary.
