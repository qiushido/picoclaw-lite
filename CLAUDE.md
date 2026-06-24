# CLAUDE.md

## 项目概述

本工程 fork 自开源项目 [picoclaw](https://github.com/sipeed/picoclaw)，已与上游断开，独立演进。用 Go 编写的超轻量级 AI Agent 基础设施，面向嵌入式和边缘设备。

remote `origin` -> <https://github.com/qiushido/picoclaw-lite.git>
remote `gitlab` -> <https://gitlab.deepseek.com/qs.du/pico.git>

## 演进方向

### 第一阶段：并发性能提升

在原有 picoclaw-lite 架构基础上，重点优化并发处理能力：

- 提升多会话/多请求的并行处理吞吐
- 优化 goroutine 调度与资源竞争
- 改进连接池和请求队列管理
- 降低高并发场景下的延迟和内存开销

### 第二阶段：Skill 与 Memory 升级

在并发性能稳定后，升级 skill 和 memory 相关能力：

- 增强 skill 注册、发现和调度机制
- 改进 memory 存储和检索效率
- 支持更灵活的 skill 编排和组合
- 优化长期记忆与上下文管理策略

## 开发相关

- 语言：Go 1.25+
- 构建：`make build`
- 测试：`make test`
- 主入口：`cmd/`
- 核心逻辑：`pkg/`
