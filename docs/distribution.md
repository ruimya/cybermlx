# Release and Homebrew publishing

Users should receive a prebuilt arm64 binary. They should not need Go, Python, Rust, Xcode, or Cargo.

## GitHub release

1. Ensure CI is green.
2. Tag the intended commit, for example `v0.2.0`.
3. Push the tag.

The release workflow runs tests and vet, builds a stripped arm64 binary with embedded version metadata, applies an ad-hoc macOS signature, creates a tarball, and publishes `checksums.txt`.

```bash
git tag -s v0.2.0 -m "CyberMLX v0.2.0"
git push origin v0.2.0
```

## Homebrew tap

The release script also renders `cybermlx.rb` from `packaging/homebrew/cybermlx.rb.tmpl` using the release version and archive SHA-256. Copy that formula into `Formula/cybermlx.rb` in a `homebrew-tap` repository.

Users can then install with:

```bash
brew install ruimya/tap/cybermlx
```

This tap is the appropriate first distribution channel for a specialized project. After stable releases, public usage, and repository review, the same formula can be proposed to `homebrew-core`; the project should not depend on core acceptance for its initial release.

The formula owns only the executable. Its caveats direct users to `cybermlx doctor`, explain that models remain under `~/Models`, and point to the preview-first uninstall flow. Model files must never be placed in the Homebrew Cellar.

Official Developer ID signing and notarization can replace the ad-hoc signature later by adding signing secrets to the release workflow. Checksums remain mandatory either way.
