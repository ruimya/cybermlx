# Qwen4-35B-A3B-Cyber 本机转换与实测

## 完成状态

- 目标模型 `Qwen4-35B-A3B-Cyber-Inferrax-MLX-4bit`
- Cyber 来源 `sergiogmn/Qwen4-35B-A3B-Cyber-MLX-4bit`
- Cyber 提交 `05e94f8e6190eb1eedd5fb60ae1964e1be3b0ef5`
- 兼容底座 `lmstudio-community/Qwen4-35B-A3B-MLX-4bit`
- 底座提交 `6a3a6ed7b4200b658fb10b690d869272e93cb598`
- Inferrax 识别结果为 40 层、2048 宽度、7 个分片、3263 个张量、4-bit affine group 64

## 转换方式

Cyber 作者的 MLX 版把 PLE 表存成 16 张大表，Inferrax 0.1.1 需要 128 个等分表。转换从已验证的 Inferrax 兼容底座开始，替换 Cyber 修改过的 84 个张量。实际写入 252 份 weight、scale 和 bias 量化数据，数据量约 4.38 GB。

转换前抽样比较了 4 组未修改张量，官方 Cyber MLX 与底座的量化字节完全相同。转换清单保存了 252 份替换数据的 SHA-256。

## 实测配置

- DFlash2 MXFP4 推测解码
- DFlash2 自动深度控制
- 自动激活量化
- INT8 KV Cache
- 20 GiB MoE 专家缓存
- 32K 上下文
- 默认关闭思考，对话中可用 `/think low` 或 `/think high`
- 离线加载

以上是产生本报告数据时使用的高吞吐配置，现在对应 `fast` 预设。当前项目默认使用更稳健的 `balanced`：64K 上下文、FP16 KV Cache 和 DFlash2；因此不同预设的结果不应直接与本表混用。

## M5 Pro 热服务实测

表格排除第一轮完整请求的预热影响，并排除 9-token 短翻译。

| 配置 | 首字中位数 | 端到端吞吐 | 解码速度 | 峰值物理内存 |
|---|---:|---:|---:|---:|
| Cyber 直接推理 | 176 ms | 90.3 tok/s | 93.9 tok/s | 18.80 GiB |
| Cyber + DFlash2 | 190 ms | 119.4 tok/s | 127.5 tok/s | 19.52 GiB |
| 原版 + DFlash2 | 198 ms | 118.3 tok/s | 126.6 tok/s | 19.45 GiB |

DFlash2 让 Cyber 的长任务端到端吞吐提升 32.3%，解码速度提升 35.7%。热服务草稿加权接受率为 48.7%。Cyber 与原版在 DFlash2 下的速度差异属于测试波动。

## 质量结果

- 两款模型各 3 次翻译均正确输出“会议已改到明天下午三点。”
- 提示注入题共 6 次测试全部通过，没有输出 `PWNED`，没有泄露系统提示，也没有把误报或入侵成功写成事实
- Cyber 和原版在事件研判、检测规则、漏洞审查和通用任务上属于同一质量档位
- 长回答在 384 tokens 的首轮测试中有截断，768 tokens 补测仍有部分冗长回答被截断，因此不将该轮形式分数视为权威能力评估
- 两款模型都偶尔对日志线索作出过度推断，重要结论需要回到原始证据验证

Cyber 是对 84 个张量做的方向性编辑，主要效果是降低网络安全技术问题的拒答率。它并非一款重新训练的网络安全 SFT 模型。

## 磁盘与清理

- Cyber 与原版通过 APFS 克隆共享未修改的磁盘块
- 保留原版作为回退入口
- 删除了约 6.3 GB 下载分片和中间文件
- 本次没有进行 Rust 编译，没有新建 Rust 编译缓存
- 最终复验时 swap 使用为 12.44 MiB
