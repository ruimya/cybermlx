# Inkling-2-Mini-Cyber M5 Pro validation

## Reproducible inputs

- Cyber MLX source: `0xroyce/Inkling-2-Mini-Cyber-MLX-4bit@41732f51e315c1572002a3d3d2b7954a353bbb67`
- Cyber LoRA provenance: `sergiogmn/Inkling-2-Mini-Cyber-LoRA@b16b94397a8a44ba65c8695568fcac12e81ca1df`
- Compatible base: `lmstudio-community/Inkling-2-Mini-MLX-4bit@af9152e595415dd13dce300f88fcadbc845fb659`
- DFlash2 draft: `incoai/Inkling-2-Mini-DFlash2@4f9088ea66c21f2b99ed657d1941c306b03e84d2`

## Conversion

The source contains 20 Cyber-edited `o_proj` roots at 8-bit while the compatible base stores those roots at 4-bit. CyberMLX preserves all 60 edited weight/scale/bias entries in a separate overlay instead of requantizing them.

- Payload bytes: 150,405,120
- Complete overlay bytes: 150,413,048
- Overlay SHA-256: `b8db8074a4068638357a72cb31972c3c0d8718494308a3caa7a0582c2657797c`
- Final precision: base mixed 4-bit/NVFP4 layout plus selected 8-bit affine Cyber tensors

The full verifier checked every entry hash, the complete overlay hash, masked base keys, index routing, configuration, and splice metadata.

## Balanced runtime

- 64K maximum context
- FP16 KV cache
- MXFP8 DFlash2 with automatic clipping
- automatic activation quantization
- 16 GiB expert cache
- medium thinking
- one prefix-cache entry
- one concurrent request

## Recorded M5 Pro run

| Metric | Result |
|---|---:|
| 64K startup | successful |
| Throughput | about 73.7 tok/s |
| Time to first token | 352 ms |
| DFlash2 weighted acceptance | 52.2% |
| Peak physical memory | about 19.4 GiB |

This is a local sizing and launch validation, not a controlled quality comparison with Qwen or other Cyber models. Hardware state, prompt, output length, and Inferrax version can materially change performance.
