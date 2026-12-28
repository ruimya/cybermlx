# Apple Silicon tuning

The defaults reflect measured behavior on an M5 Pro rather than theoretical maximum context length.

| Preset | Context | KV cache | DFlash2 | Activation quantization | Intended use |
|---|---:|---|---|---|---|
| balanced | 64K | FP16 | on | auto | Default interactive and agent use |
| fast | 32K | INT8 | on | auto | Lower memory pressure and high throughput |
| quality | 64K | FP16 | off | off | Precision comparisons and regression checks |

FP16 KV cache improves cache precision but consumes more unified memory as context grows. A configured 64K ceiling does not reserve the full cache immediately, yet long concurrent sessions can still create substantial pressure. Keep concurrency at one for the 35B-A3B model unless measurements on the target Mac justify more.

DFlash2 changes decoding performance, not the underlying Cyber weights. Always compare direct and speculative decoding when diagnosing output differences.
