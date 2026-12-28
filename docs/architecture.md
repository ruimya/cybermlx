# Architecture and integrity model

CyberMLX is a dependency-free Go CLI. Recipe JSON, revision-pinned upstream manifests, and expected tensor hashes are embedded into the release binary with `go:embed`.

## Shared setup pipeline

Every recipe follows the same guarded flow:

1. load embedded source, base, draft, and expected-output manifests;
2. resume and checksum-verify missing base or DFlash2 files;
3. range-download only source safetensors headers;
4. derive the selected tensors and require an exact root/entry count;
5. range-download only the selected payloads;
6. require every payload to match its independently pinned SHA-256;
7. APFS-clone the compatible base into a hidden `.building` directory;
8. apply the recipe-specific conversion;
9. write provenance and conversion manifests;
10. atomically rename the completed directory into place.

The final verifier does not trust only the build result. It reopens the published model, checks its structure and metadata, and hashes every Cyber tensor again.

## Qwen in-place delta

The Qwen recipe selects layers 8–35 across four projection families. It requires exactly 84 tensor roots and 252 quantized weight/scale/bias entries.

The source and compatible base entries must have identical dtype, shape, and byte length. CyberMLX then replaces only those payload bytes in the APFS clone. Safetensors headers remain unchanged. Approximately 4.38 GB of Cyber ranges are downloaded rather than a complete second checkpoint.

## Inkling mixed-precision overlay

The Inkling source has 20 Cyber-edited `o_proj` roots at 8-bit while the compatible base holds those tensors at 4-bit. Their byte layouts are intentionally different, so an in-place replacement would be invalid.

CyberMLX instead:

1. downloads the 60 selected 8-bit weight/scale/bias payloads;
2. writes a deterministic 150,413,048-byte safetensors overlay;
3. checks the complete overlay against the pinned SHA-256 `b8db8074a4068638357a72cb31972c3c0d8718494308a3caa7a0582c2657797c`;
4. renames the old 4-bit tensor keys in cloned shard headers using an equal-length prefix, leaving data offsets untouched;
5. routes the public tensor names to the overlay and the masked names to their original shards in `model.safetensors.index.json`;
6. installs and verifies the pinned Cyber configuration and splice metadata.

The rest of the model remains in the efficient base precision. This is an explicit mixed 4/8-bit result, not an accidental partial conversion.

## Failure behavior

- Existing final outputs are never overwritten.
- Downloads use partial files or verified range caches and can resume.
- A bad tensor hash invalidates its cached ranges so the next attempt can redownload them.
- Cross-origin redirects do not receive the Hugging Face authorization header.
- A conversion is never published until all pinned identities pass.
- Cleanup refuses to run while a build lock is active.
- Model cleanup and removal are preview-only until `--yes`; package uninstall is delegated to Homebrew or the standalone installer.

## Repository layout

```text
cmd/cybermlx/          CLI and friendly model selection
internal/recipe/       embedded recipes, manifests, and aliases
internal/download/     authenticated resume and checksum verification
internal/safetensors/  bounded header parsing and region hashing
internal/buildmodel/   APFS clone, in-place delta, and overlay conversion
internal/verify/       independent output and routing verification
internal/runtime/      model-specific launch presets
internal/setup/        idempotent first-run orchestration
internal/lifecycle/    preview-first cleanup and model removal
internal/bench/        local defensive-task performance checks
```
