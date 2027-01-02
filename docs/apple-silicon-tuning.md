# Apple Silicon tuning

Start with `balanced`. The measurements below cover different workloads on an M4 and an M5 Pro.

## Presets

| Model / preset | Context | KV cache | DFlash2 | Activation quantization | Thinking | Expert cache |
|---|---:|---|---|---|---|---:|
| Inkling `balanced` | 64K | FP16 | MXFP8 | auto | medium | 16 GiB |
| Inkling `fast` | 32K | FP16 | MXFP8 | auto | off | 16 GiB |
| Inkling `quality` | 64K | FP16 | off | off | medium | 16 GiB |
| Qwen `balanced` | 64K | FP16 | MXFP4 | auto | off | 20 GiB |
| Qwen `fast` | 32K | INT8 | MXFP4 | auto | off | 20 GiB |
| Qwen `quality` | 64K | FP16 | off | off | off | 20 GiB |

The API processes one request at a time. Qwen balanced and fast keep one prefix-cache entry and limit the scheduler to 256 tokens per batch. This batch size is independent of the context window. Quality disables speculation and prefix caching.

## First-token latency

An editor may send a large system prompt, tool definitions and conversation history before the user's question. Processing that input can take minutes on a base M4 even if the model generates quickly afterwards. Measure the first response separately from decode throughput.

1. Send a short streaming request using the [README example](../README.md#connect-your-editor).
2. Inspect `curl -s http://127.0.0.1:18080/health`. Check `active_requests`, `prefix_cache.hits`, `prefix_cache.cached_tokens_read` and `speculative.accepted`. A successful models endpoint only confirms the server is up.
3. Repeat the request with a shared prefix. Cache hits depend on the exact tokens. A restart clears GPU state, and another conversation can evict the one entry.
4. If only editor requests stall, reduce attached tools and history. Disable extra reasoning in the client as it can override the server default. Keep the client context at or below the selected preset's limit.

### Qwen on M4 with 32 GiB

On macOS 15.6, each run started a fresh balanced server, then streamed 49, 561 and 4,145 prompt tokens in sequence. The latter two prompts shared a repeated text prefix. The table shows time to first content on one run per batch size. Cache boundaries vary with the batch size.

| Tokens per batch | 561 tokens | 4,145 tokens | Reused tokens on the longer request |
|---|---:|---:|---:|
| 1,024 | 2.82 s | 79.18 s | 13 |
| 256 | 3.16 s | 27.37 s | 525 |
| 128 | 4.23 s | 25.80 s | 525 |

The 256-token setting balances shorter requests with long editor prompts. An identical 4,145-token repeat took 0.11 s to first content at 256, with 4,140 tokens already cached. A new session has an empty cache.

In a separate test, the ZCode desktop client ran in an empty workspace with four tools, reasoning disabled and the request `Only reply with OK. No tools.` Both calls returned `OK`. At 256 tokens per batch the first call took 121 s end to end and a repeat took 7 s, reusing 8,162 tokens. Earlier runs at 1,024 took 282 s and 70 s respectively. These are single observations with a reduced tool set. A full editor session can take substantially longer.

## Which precision matters

FP16 KV cache improves attention-cache precision; it does not turn model weights into FP16. Its memory cost grows with actual context and concurrency.

Inkling's model weights intentionally remain mixed:

- the compatible base keeps its existing 4-bit/NVFP4 and upstream mixed-precision layout;
- the 20 Cyber-edited `o_proj` roots remain 8-bit;
- converting the entire base to 8-bit is not expected to add equivalent Cyber quality and would materially increase bandwidth and storage.

`quality` disables speculative decoding and activation quantization for regression comparisons. It is not automatically more useful for every task, and it will be slower.

## Context sizing

64K is the tested default ceiling, not a guaranteed usable prompt size under arbitrary load. Reduce to `fast` when:

- memory pressure or swap becomes persistent;
- other large applications must remain open;
- time to first token grows unacceptably;
- a client creates unexpectedly large histories.

Keep one server per model and one concurrent generation until your own measurements justify more. Two loaded models can consume substantially more memory than either model's individual benchmark.

## Measured reference points

On the project M5 Pro:

- Inkling Cyber `balanced`: 64K startup succeeded, roughly 73.7 tok/s, 352 ms TTFT, 52.2% DFlash2 acceptance, and about 19.4 GiB peak physical memory.
- Qwen Cyber `fast`: roughly 119.4 tok/s end-to-end and 127.5 tok/s decode with DFlash2, and about 19.5 GiB peak physical memory.

These runs used different presets and are not a controlled quality comparison. Treat them as sizing references, not universal benchmarks.

Inspect exactly what will run:

```bash
cybermlx serve inkling --dry-run
cybermlx serve qwen --preset fast --dry-run
```
