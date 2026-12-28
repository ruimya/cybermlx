# Getting started

## 1. Install the binary

Use `install.sh` from a tagged GitHub release, or download `cybermlx-darwin-arm64.tar.gz` and verify it against `checksums.txt` yourself. No language runtime is required.

## 2. Install Inferrax

CyberMLX prepares model data but does not redistribute the Inferrax engine. The easiest no-compiler route is the prebuilt [Inferrax UI](https://github.com/fellowgeek/inferrax-ui); CyberMLX detects its bundled engine automatically.

For the newest performance features, install [Inferrax](https://github.com/erfanzar/inferrax) 0.1.1 or newer and place the executable at:

```text
~/Models/Inferrax/inferrax
```

Any other location works with `--inferrax`. A standalone engine takes precedence over the Inferrax UI fallback.

## 3. Diagnose before downloading

```bash
cybermlx doctor
```

Every missing item includes a concrete fix. JSON is available for automation:

```bash
cybermlx doctor --json
```

## 4. Preview and execute setup

```bash
cybermlx setup
cybermlx setup --yes
```

The first command is read-only. The second may download roughly 37–38 GB on a completely new machine. Files are pinned and verified, and interrupted downloads resume.

After the final full verification, temporary Cyber delta ranges are removed automatically. Pass `--keep-cache` only when you expect to rebuild soon.

For a non-default model root:

```bash
cybermlx setup --models-root /Volumes/FastSSD/Models --yes
```

## 5. Run and connect clients

```bash
cybermlx serve --preset balanced
```

Connect an OpenAI-compatible client to:

```text
http://127.0.0.1:18080/v1
```

Use model name `Qwen4-35B-A3B-Cyber`. If a client requires an API key for a local endpoint, use any non-empty placeholder.
