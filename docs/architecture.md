# Architecture and integrity model

CyberMLX is a dependency-free Go CLI. Recipe JSON, upstream manifests, and expected tensor hashes are embedded into the release binary with `go:embed`.

The Qwen4 Cyber flow is:

1. Read the pinned source, base, and DFlash2 manifests embedded in the binary.
2. Resume and checksum-verify any missing base or draft files.
3. Range-download each source safetensors header.
4. Select layers 8–35 and the four writer projection families declared by the recipe.
5. Require an exact 84-root / 252-entry match and byte-compatible source/target layouts.
6. Range-download only selected quantized payloads.
7. APFS-clone the compatible base model.
8. Patch selected payloads without rewriting safetensors headers.
9. Require every replacement to match an independently pinned SHA-256.
10. Write a conversion manifest and atomically publish the completed directory.

The compatible base provides Inferrax tensor naming and PLE layout. The Cyber checkpoint provides only the edited weight, scale, and bias bytes.

## Failure behavior

- Existing outputs are never overwritten.
- Downloads are resumable and use temporary or cache files until verified.
- Cross-origin redirects do not receive the Hugging Face authorization header.
- An interrupted conversion leaves a visible `.building` directory for explicit operator inspection.
- A conversion is not renamed to its final path until every pinned hash passes.

## Repository layout

```text
cmd/cybermlx/          CLI entry point
internal/recipe/       embedded recipes and upstream manifests
internal/download/     authenticated range resume and checksum verification
internal/safetensors/  bounded header parsing and region hashing
internal/buildmodel/   compatibility plan, APFS clone, and patching
internal/verify/       independent output verification
internal/runtime/      Inferrax presets and execution
internal/setup/        idempotent first-run orchestration
internal/lifecycle/    preview-first cleanup and uninstall safety
internal/bench/        local defensive-task performance checks
```
