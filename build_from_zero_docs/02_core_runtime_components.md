# 02 · 核心运行时组件

## 章节目标
- 让 LLM 依据提示词实现事件驱动内核、沙箱系统、工具注册表、存储与记忆层、模型供应商抽象。
- 在实现前通过自然语言对接口、目录、文件命名达成共识。
- 每个任务都需要指定验证手段（单元测试、集成测试或手动检验）。

---

## 任务 1 · 事件总线与消息模型
- **目标**：建立 Progress/Control/Monitor 三通道 EventBus，定义消息结构、游标与时间线。
- **建议提示词**：
  1. 「请在 pkg/events 中撰写事件流设计文档，描述三通道的职责、事件结构字段、并发模型。」
  2. 「根据设计，为 types 包添加与事件相关的结构与枚举名称，并在 docs/events.md 中同步协议说明。」
  3. 「提醒 LLM 编写事件总线实现文件的骨架，列出需要的公开函数与内部缓存策略，禁止直接写代码。」
- **测试方式**：
  - 计划在 `pkg/events/eventbus_test.go` 中撰写单元测试，覆盖订阅、发布、游标递增、时间线快照；
  - 使用 `go test ./pkg/events -run TestEventBus*` 作为验证命令；
  - 手动模拟订阅者数量大于 1 的情况，记录日志确认广播顺序。

## 任务 2 · 沙箱抽象与执行策略
- **目标**：明确定义本地、云端（Mock/Local/Remote）的 SandboxFactory、命令执行与文件系统接口。
- **建议提示词**：
  1. 「请在 pkg/sandbox/README.md 中阐述各类沙箱的差异、隔离策略、资源限制。」
  2. 「面向 pkg/sandbox/local/* 与 pkg/sandbox/mock/*，列出需要生成的接口名称、配置结构、生命周期钩子。」
  3. 「提示 LLM 说明如何包装命令执行结果（退出码、stdout/stderr、耗时信息）并记录到 docs/sandbox/testing.md。」
- **测试方式**：
  - 设计 `pkg/sandbox/local/local_test.go`，列出模拟命令执行、文件写入、权限校验的测试计划；
  - 规划一条 `go test ./pkg/sandbox/... -run TestLocalSandboxExec` 命令；
  - 准备 `scripts/manual/sandbox_smoke.sh`，通过 `echo`、`touch`、`cat` 等命令验证真实工作目录隔离。

## 任务 3 · 工具注册表与内置工具说明
- **目标**：定义通用 Tool 接口、注册表、上下文结构，以及文件系统/Bash/网络工具描述。
- **建议提示词**：
  1. 「在 docs/tools/registry.md 描述 Tool 接口方法、输入 Schema、工具上下文可访问资源。」
  2. 「要求 LLM 在 pkg/tools/registry 目录列出需要创建的文件（例如 registry.go、context.go、errors.go），并说明每个文件负责的功能。」
  3. 「针对内置工具，撰写 docs/tools/builtin.md，逐一说明 fs_*、bash_run、http_request、web_search 的意图与使用前置条件。」
- **测试方式**：
  - 为注册表规划 `pkg/tools/registry_test.go`，列出用例：重复注册、按名称实例化、生命周期管理；
  - 使用 `go test ./pkg/tools -run TestRegistry*` 检验；
  - 手动在 docs 中准备一个工具调用流程示例（仅文字），并通过 `make docs` 检查文档链接无误。

## 任务 4 · 存储层与多级记忆
- **目标**：搭建 JSONStore、VectorStore、Working/Text/Semantic Memory 的接口及配置描述。
- **建议提示词**：
  1. 「在 pkg/store 目录下规划 JSONStore、MemoryStore、接口分层，描述 CRUD、分页与元数据的要求。」
  2. 「编写 docs/memory/system.md，解释 Text/Working/Semantic 三层记忆如何装载、过期与被 LLM 更新。」
  3. 「提示 LLM 在 pkg/memory 中列出 consolidator、provenance、ttl manager 等组件及它们的文件名。」
- **测试方式**：
  - 设计 `pkg/store/jsonstore_test.go`、`pkg/memory/memory_test.go` 的测试计划，覆盖保存/加载消息、TTL 过期、向量检索；
  - 指定 `go test ./pkg/store ./pkg/memory -run Test*` 作为命令；
  - 准备 `scripts/manual/memory_smoke.sh`，通过 CLI 向 store 注入示例数据，再调用语义检索接口验证匹配率。

## 任务 5 · 模型提供方与路由
- **目标**：抽象 ProviderFactory、ModelConfig、路由策略（quality/cost/custom profiles）。
- **建议提示词**：
  1. 「在 docs/providers/overview.md 描述当前计划支持的模型供应商、凭证加载方式、退避策略。」
  2. 「提示 LLM 在 pkg/provider 中列出核心接口（Factory、StreamClient、RetryPolicy）以及配置结构的字段说明。」
  3. 「针对路由，要求在 pkg/router 目录说明如何根据 profile 选择模型、如何 fallback，并在 docs/routing.md 记录流程图。」
- **测试方式**：
  - 规划 `pkg/provider/provider_test.go` 与 `pkg/router/router_test.go`，分别覆盖 API Key 缺失、模型切换、Fallback；
  - 使用 `go test ./pkg/provider ./pkg/router -run Test*`；
  - 编写 `scripts/manual/router_dryrun.sh`，通过伪造环境变量验证 quality/cost 路由行为。

## 任务 6 · 章节验收
- **目标**：确认核心运行时文档、接口说明、测试计划均已就绪。
- **建议提示词**：
  1. 「让 LLM 输出一份本章完成度报告，列出所有已创建文件、剩余风险与对下一章的依赖。」
  2. 「要求整理一份测试执行日志目录结构（例如 docs/testlogs/core-runtime/），并描述如何归档 go test 输出。」
- **测试方式**：
  - 检查 `docs/testlogs/core-runtime` 是否存在且包含最新日期的日志文件；
  - 审阅完成度报告中的任务列表与真实文件相符；
  - 运行 `git status` 确认所有文档已提交或记录。

> 完成本章后，即可进入 `03_workflow_and_server.md`，继续以提示词驱动 LLM 构建 Middleware、Workflow Agent 与 HTTP/MCP 服务。
