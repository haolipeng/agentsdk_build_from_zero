# 01 · 环境与基础设施规划

## 章节目标
- 明确从零搭建 AgentSDK 同等项目所需的开发环境、依赖与目录结构。
- 通过提示词指引 LLM 逐步生成初始化脚本、配置文件与文档。（仅描述内容，不直接给出代码）
- 在每个子任务结束时，通过命令或文档校验方式验证成果。

---

## 任务 1 · 项目蓝图与目录初始化
- **目标**：让 LLM 先产出项目蓝图文档，列出顶层目录、模块划分、依赖矩阵。
- **建议提示词**：
  - 「请撰写一份《系统蓝图》文档，列出核心模块、依赖关系、事件流与接口契约，并标明每个模块计划放置的目录。」
  - 「根据蓝图，在 docs/blueprint 目录下列出每个阶段需要创建的文件清单及其职责说明。」
- **测试方式**：
  - 检查 `docs/blueprint/overview.md` 是否存在且包含模块清单；
  - 运行 `ls` / `tree` 验证顶层目录结构与蓝图一致；
  - 审阅文档是否覆盖 Agent 层、Backend 层、基础设施层。

## 任务 2 · 开发环境脚本与依赖声明
- **目标**：通过提示让 LLM 生成安装 Go、配置 GOPATH、设置环境变量、引入 go.mod 的描述性文档与脚本骨架。
- **建议提示词**：
  - 「请描述在 scripts/setup 中应包含哪些 Shell 脚本及它们负责的依赖安装步骤。」
  - 「在 docs/setup.md 中说明如何校验 Go 版本、如何填充 go.mod 的 module 名称与需要的最小依赖集合。」
- **测试方式**：
  - 执行 `go version` 并记录输出到 setup 日志；
  - 使用 `go env GOPATH` 验证变量；
  - 运行 `go mod tidy` 确认依赖解析成功（无代码情况下，验证 go.sum 生成）。

## 任务 3 · 开发质量与自动化工具链
- **目标**：指导 LLM 规划 lint、格式化、预提交钩子与 CI 配置。
- **建议提示词**：
  - 「请在 `.golangci.yml` 的说明文档中列出需要启用的 linters、排除规则及执行频率。」
  - 「为 `.github/workflows/ci.yml` 编写自然语言描述，涵盖 gofmt 校验、go test、静态检查、构建产物。」
- **测试方式**：
  - 运行 `golangci-lint run ./...` 并保留日志；
  - 执行 `go fmt ./...` 验证无差异；
  - 触发 GitHub Actions（或本地 `act`）查看 CI 成功状态。

## 任务 4 · 基础监控与可观测性准备
- **目标**：在无实现代码的阶段，先规划日志、Tracing、Metrics 的结构与依赖。
- **建议提示词**：
  - 「生成一份 `docs/observability.md`，描述如何集成 OpenTelemetry、日志分级策略以及导出端点。」
  - 「提示 LLM 在 `pkg/telemetry` 下列出需要的文件及接口名称，并说明每个接口负责的指标。」
- **测试方式**：
  - 在文档中定义 `otelcol`/Jaeger/Prometheus 的启动命令，并使用 `curl http://localhost:4318` 等方式检查端点可访问；
  - 规划 `go test ./pkg/telemetry -run TestExporterConfig` 以验证配置解析函数（仅描述测试用例）。

## 任务 5 · 手动验收清单
- **目标**：收敛本章成果，确保一切可复现。
- **建议提示词**：
  - 「请汇总一份 checklist.md，列出本章所有脚本、文档、配置是否齐全，给出逐项验证方法。」
  - 「让 LLM 记录执行 `go env`、`go list`、`golangci-lint run` 的截图或日志存放路径。」
- **测试方式**：
  - 逐项打勾 checklist；
  - 手动复核日志是否记录到 docs/logs 目录；
  - 使用 `git status` 保障无遗漏文件。

> 完成本章后，再进入 `02_core_runtime_components.md`，按照同样方式驱动 LLM 构建核心运行时代码。
