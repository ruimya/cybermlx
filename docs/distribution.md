# Release and Homebrew publishing

Users receive prebuilt arm64 `cybermlx` and `inferrax` executables in one verified archive. They do not need Go, Python, Rust, Xcode, or Cargo.

Inferrax remains a separate executable; it is not embedded into the Go binary or committed as a Mach-O file. `scripts/inferrax-version.sh` pins v0.1.1 to immutable commit `122c14fdf2414d1f97b5277ca21e477320c1ff1d`. The release job compiles that source for the Apple Silicon baseline with thin LTO, one codegen unit, and the current Metal 4.1 SDK. The upstream runtime still performs runtime capability detection and falls back on older supported macOS versions. The build uses isolated Cargo home and target directories, validates the source revision, version, architecture, and MIT license hash, then deletes the entire temporary Rust tree.

Ordinary push and pull-request CI runs the fast Go, repository, and Formula checks on Linux. Release builds are always gated by the complete distribution job on an Apple Silicon runner: it builds the pinned runtime from source, creates and signs the release archive, verifies its exact contents and checksum, then performs a standalone install, executable smoke test, and uninstall in isolated directories. Maintainers can launch the same Apple Silicon path manually through the `Integration` workflow, or run it locally with `make integration`; only contributors and release maintainers need Rust.

## GitHub release

1. Ensure CI is green.
2. Tag the intended commit, for example `v0.2.0`.
3. Push the tag.

The release workflow runs tests and vet, builds both pinned arm64 executables, applies ad-hoc macOS signatures, creates one tarball with both licenses and provenance, verifies the complete install/uninstall lifecycle, and publishes `checksums.txt`.

```bash
git tag -s v0.2.0 -m "CyberMLX v0.2.0"
git push origin v0.2.0
```

## Homebrew tap

The CyberMLX repository also serves as its Homebrew tap, so publishing does not require a second repository. The release script renders `cybermlx.rb` from `packaging/homebrew/cybermlx.rb.tmpl` using the release version and archive SHA-256. After publishing the release assets, the release workflow copies that exact formula to `Formula/cybermlx.rb` on `main`.

Because the repository is named `cybermlx` rather than `homebrew-cybermlx`, users register its explicit URL once:

```bash
brew tap ruimya/cybermlx https://github.com/ruimya/cybermlx
brew trust ruimya/cybermlx
brew install cybermlx
```

Current Homebrew releases require the one-time `trust` step for every non-official tap. Older releases without `brew trust` can omit it. The first two commands record and trust the tap; subsequent upgrades only need normal Homebrew commands:

```bash
brew update
brew upgrade cybermlx
```

This repository-backed tap is the appropriate first distribution channel for a specialized project. After stable releases, public usage, and repository review, the same formula can be proposed to `homebrew-core`; the project should not depend on core acceptance for its initial release.

The formula owns both executables and their licenses. Its caveats direct users to the single guided entry point, `cybermlx setup`, and explain that models remain under `~/Models`. Model files must never be placed in the Homebrew Cellar.

For an audited local release, a maintainer may set `INFERAX_BINARY` and `INFERAX_LICENSE_FILE` before invoking `scripts/release.sh`; the helper still validates the binary's version and arm64 Mach-O architecture. Ordinary release CI builds from the pinned source commit.

Official Developer ID signing and notarization can replace the ad-hoc signature later by adding signing secrets to the release workflow. Checksums remain mandatory either way.
