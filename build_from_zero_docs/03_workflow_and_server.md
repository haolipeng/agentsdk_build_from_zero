# 03 · 工作流、Middleware 与服务编排

## 章节目标
- 引导 LLM 复现 Middleware 洋葱模型、Workflow Agent、Room/Pool 协作机制以及 HTTP / MCP 服务入口。
- 通过提示词驱动实现各阶段文档、接口定义与测试计划，继续保持「无直接代码」原则。

---

## 任务 1 · Middleware 栈设计
- **目标**：定义中间件接口、优先级规则、WrapModelCall/WrapToolCall 拦截点以及内置中间件的职责。
- **建议提示词**：
  1. 「请在 docs/middleware/stack.md 中描述 Middleware Stack 的执行顺序、优先级范围以及请求/响应流转图。」
  2. 「在 pkg/middleware 目录列出需要的文件名称（stack.go、middleware.go、context.go 等），说明它们的职责和公开函数。」
  3. 「为每个内置中间件撰写说明：summarization、filesystem、subagent、memory、hitl、todo、pii，强调配置字段与依赖。」
- **测试方式**：
  - 计划在 `pkg/middleware/stack_test.go` 中撰写用例，验证优先级排序、拦截路径、工具注入；
  - 使用 `go test ./pkg/middleware -run TestStack*`；
  - 编写手动验证步骤：创建一个示例 AgentConfig，检查中间件注册顺序与日志输出。

## 任务 2 · Workflow Agent 与协作模型
- **目标**：描述 Parallel/Sequential/Loop Agent 的执行策略、事件元数据以及与 Room/Pool 的交互。
- **建议提示词**：
  1. 「在 docs/workflow/agents.md 中阐述三类 Workflow Agent 的调度逻辑、迭代变量、错误恢复策略。」
  2. 「提示 LLM 在 pkg/agent/workflow 下列出并解释需要创建的文件（parallel.go、sequential.go、loop.go、scheduler.go 等）。」
  3. 「在 docs/workflow/testing.md 中记录如何为每种 Agent 编写针对性的单元测试与集成测试计划。」
- **测试方式**：
  - 设计 `pkg/agent/workflow/parallel_test.go` 等测试文件；
  - 运行 `go test ./pkg/agent/workflow -run TestParallel*`；
  - 准备 `scripts/manual/workflow_demo.sh`，调用 CLI 或 HTTP 接口触发示例工作流，并记录事件时间线。

## 任务 3 · HTTP Server 与评估接口
- **目标**：规划 `cmd/agentsdk serve`、`/v1/agents/chat`、`/v1/evals/*`、`/v1/workflows/demo/*` 等 HTTP 端点的提示词。
- **建议提示词**：
  1. 「在 docs/server/http.md 描述各 API 的路径、请求字段、响应结构、依赖组件。」
  2. 「提示 LLM 在 cmd/agentsdk 文档中说明 CLI 参数（addr、workspace、store、template、model、config）以及配置文件加载逻辑。」
  3. 「在 docs/testing/http.md 中规划如何使用 curl/postman/newman 进行接口验证，列出示例请求与预期状态码。」
- **测试方式**：
  - 制定 `scripts/manual/http_smoke.sh`，依次调用 chat、stream、eval、workflow API 并检查响应；
  - 使用 `go test ./pkg/server -run TestChatHandler` 作为单元测试命令；
  - 准备 `postman` Collection，描述使用 newman 执行的命令与断言。

## 任务 4 · MCP 服务与工具暴露
- **目标**：定义 MCP Server 端点、注册工具（echo、docs_get、docs_search）及其安全策略。
- **建议提示词**：
  1. 「在 docs/mcp/overview.md 中描述 MCP 协议、认证机制、工具注册流程。」
  2. 「提示 LLM 在 pkg/mcpserver 下列出 server.go、tool_registry.go、http_handler.go 等文件需要实现的接口与职责。」
  3. 「在 docs/mcp/testing.md 中写明如何用 MCP 客户端脚本探测 `/mcp` 端点、列出工具与执行 echo。」
- **测试方式**：
  - 规划 `go test ./pkg/mcpserver -run TestMCP*`；
  - 准备 `scripts/manual/mcp_smoke.sh`，通过 curl 或专用客户端调用 `/mcp`；
  - 记录工具列表输出与返回时间，便于性能分析。

## 任务 5 · 端到端验证与回归
- **目标**：将 Agent、Middleware、Workflow、HTTP/MCP 全链路串联，定义回归测试与评估策略。
- **建议提示词**：
  1. 「在 docs/e2e/scenarios.md 中列出典型场景：单 Agent 执行、Workflow 并行、长记忆检索、MCP 工具调用。」
  2. 「提示 LLM 说明如何编写 `tests/e2e/*.md` 的执行手册，覆盖启动服务器、发送请求、校验日志。」
  3. 「要求 LLM 规划一套评估指标（成功率、平均时延、工具调用次数），并描述如何记录到 `docs/evals/report.md`。」
- **测试方式**：
  - 执行 `make e2e`（或描述中的脚本）跑通端到端脚本；
  - 收集日志到 `docs/testlogs/e2e`；
  - 运行 `git status` 确认 e2e 文档和日志纳入版本控制或忽略策略。

## 任务 6 · 章节总结与交付物清单
- **目标**：确保所有服务、Workflow、Middleware 相关文档、测试计划与提示词已生成。
- **建议提示词**：
  1. 「请编写一份章节总结，列出每个任务完成情况、相关文件路径、测试命令是否执行。」
  2. 「整理 `docs/roadmap.md`，描述下一步迭代（如多租户、扩展工具、权限系统）及其所需提示词。」
- **测试方式**：
  - 审阅总结文档内容与真实文件一致；
  - 检查 `docs/roadmap.md` 是否包含最新迭代计划；
  - 执行 `go test ./...` 观察是否所有测试计划已覆盖（若存在待实现的用例，应记录 TODO）。

> 至此，build-from-zero 复现文档已覆盖全栈组件，可在此基础上继续扩展更多提示词或实践指南。
