# CC Switch integration

Start one local endpoint first:

```bash
cybermlx serve inkling
# or: cybermlx serve qwen
```

## Endpoint values

| Model | Base URL | Model ID | Context | Suggested max output |
|---|---|---|---:|---:|
| Inkling | `http://127.0.0.1:18082/v1` | `Inkling-2-Mini-Cyber` | 65536 | 8192 |
| Qwen | `http://127.0.0.1:18080/v1` | `Qwen4-35B-A3B-Cyber` | 65536 | 8192 |

Use any non-empty local placeholder for an API key if CC Switch requires one.

## DeepSeek Harness

Create a custom local provider under DeepSeek Harness with:

- API/protocol: OpenAI Completions
- Base URL: the selected row above, including `/v1`
- Model ID: exactly the selected row above
- Context window: `65536`
- Max output tokens: `8192`
- Timeout: `240000` ms
- Store support: off
- Developer-role support: off

If reasoning-effort controls are exposed, keep the provider default first and verify each setting with your installed CyberMLX release before relying on it.

## Z Code

Create a custom provider under Z Code with:

- Kind: OpenAI-compatible
- Base URL: the selected row above, including `/v1`
- Model ID: exactly the selected row above
- Context limit: `65536`
- Output limit: `8192`
- Enabled: on

## Scope

These providers are intended only for CC Switch's DeepSeek Harness and Z Code sections. Do not add them to Codex. CyberMLX itself never edits the CC Switch database, client sessions, installation identifiers, or shell configuration.

Keep the local API bound to `127.0.0.1`. If CC Switch reports a connection error, confirm the server is still running and that the selected model's port matches the provider.
