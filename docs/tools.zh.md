# MCP 工具

<p>
  <a href="./tools.md">English</a> · <a href="./tools.zh.md">简体中文</a> · <a href="../README.zh.md">README</a>
</p>

参数是 PascalCase。路径必须是绝对路径。没有单独的「打开工作区」步骤。服务端暴露 17 个工具。

`initialize` 时，服务端会在 `instructions` 里附上一段短索引（新会话建立时动态刷新）：工作区根路径、存在的 `AGENTS.md` 和 `CLAUDE.md`，以及 `.agents/skills/*/SKILL.md` 里每个技能的 `name — description — 绝对路径`。由于 Gemini 等 MCP 客户端会跨变更缓存 `initialize` 的 `instructions` 与工具描述，建议会话连接时先调用 `workspace_context` 获取实时内联的 `AGENTS.md` / `CLAUDE.md` 正文与最新技能索引。`SKILL.md` 正文仍按需用 `read_file` 读取；如果只需技能索引，也可调用 `list_skills`。

| 工具 | 作用 |
|---|---|
| `read_file` | 读工作目录内文本（带 1-based 行号，单次最多 800 行 / 46080 字节）或内联 PNG/JPEG/GIF/WebP 图片（≤5MB）。被截断时，标题会写出下一次要用的 `ByteOffset`；若行窗口也截断了，还会写出下一个 `StartLine` |
| `write_file` | 在工作目录内创建或覆盖普通文件。已存在时要 `Overwrite` 或 `Append` |
| `edit_file` | 精确替换 `Target` 为 `Replacement`（默认要求唯一匹配，全部替换需 `ReplaceAll: true`） |
| `list_dir` | 列目录 |
| `grep_search` | 搜文件内容，可正则、可忽略大小写 |
| `find_by_name` | 按 glob 找文件名，例如 `*.go` |
| `code_outline` | 零 LLM 确定性代码结构大纲（Go AST + Python、TS/JS、Rust、C/C++/Java/Kotlin/C#/Swift、Ruby、PHP、Shell 与 Markdown 标题及行号范围），无需读完整文件即可定位（支持 `MaxDepth`、`MaxFiles`、`IncludePrivate`） |
| `run_command` | 在工作目录跑 zsh（无 zsh 时回退 `/bin/sh`），沙箱开启时包在操作系统沙箱里。Windows 上使用 `cmd.exe /C`，没有沙箱。非守护进程会先等；超时返回 task id |
| `manage_task` | `list` / `status` / `send_input` / `kill` 后台命令 |
| `execute` | Code Mode：在内置独立纯 Go worker 里调用 `await tools.*`、`await gather([...])`（单脚本最高 8 路并发工具调用）及 `mem.set` / `mem.get` / `mem.has` / `mem.delete` / `mem.keys` / `mem.clear`（服务端会话草稿区） |
| `poll_execution` | 等还在跑的 `execute` |
| `cancel_execution` | 取消 `execute` |
| `session_memory` | `get` / `set` / `delete` / `list` / `clear` 服务端内存草稿区（`Key`、`Value`，支持 JSON 或纯文本，单作用域上限 64 个键 / 单值 256 KB / 总计 2 MB），与 `execute` 内的 `mem.*` 互通 |
| `manage_plan` | `set` / `get` / `clear` 会话级分阶段计划（`Goal`、带 `pending`/`in_progress`/`done`/`skipped`/`failed` 状态的 `Steps` 及持久化关键结论 `Findings`，各最多 25 条），实时显示在 `/web` 审计页 |
| `workspace_context` | 返回工作区实时上下文 JSON：工作区根路径、内联的 `AGENTS.md` / `CLAUDE.md` 正文（单文件上限 16 KB，超出带 `truncated`），以及最新 `.agents/skills/*/SKILL.md` 索引（不含技能正文），整包控制在 56 KB 内。会话连接时优先调用，避免依赖客户端缓存 |
| `list_skills` | 返回工作区技能索引 JSON：每个 `.agents/skills/*/SKILL.md` 的名字、一行描述和绝对路径，以及存在的 `AGENTS.md` / `CLAUDE.md`。不含文件正文。JSON 控制在 56 KB 内，装不下的技能计入 `omitted` |
| `server_info` | 当前接法和 MCP 地址，并带 `sandbox`（`seatbelt`、`bwrap` 或 `none`）。不读文件 |

`run_command` 常用：`CommandLine`、`toolSummary`、`WaitMsBeforeAsync`、`IsDaemon`、`Confirm`。

网页搜索、浏览器、定时任务、子代理调度不在范围内。

## 初始化索引

MCP `initialize` 下发的 `instructions` 以工具说明开头，接着是 `Workspace root:`，然后是工作区根下存在的 `AGENTS.md` 和 `CLAUDE.md`。每一行约定都带绝对路径，并说明动手前先读。技能只索引 `<workspace>/.agents/skills/*/SKILL.md`，不扫描 `.claude/skills`、`.opencode/skills`，也不扫描工作区根下的 `skills/`。每个技能一行，格式是 `name — description — 绝对路径`，取自 YAML frontmatter。这份 frontmatter 不可信：`name` 和 `description` 会清洗并限长，文件正文不会复制进 instructions。需要全文时再用 `read_file`。索引会在约定文件或 `SKILL.md` 的 mtime 变化时动态刷新给新发起的 `initialize` 会话，普通工具调用不会再次遍历技能目录。instructions 控制在 8 KB 以内。工作区根路径和约定文件排在最前。技能列不下时，保留按名称排在前面的条目，末尾加上 `… and M more skills, call list_skills`。`workspace_context` 会实时读取并内联 `AGENTS.md` / `CLAUDE.md` 正文（单文件上限 16 KB）及最新技能索引（整包 56 KB 上限），帮助带缓存的客户端一次拉取最新规则；`list_skills` 返回不含正文的 JSON 索引，最多 200 个技能，并把 JSON 控制在 56 KB 内，装不下的部分计入 `omitted`。

## 等待

非守护命令在服务端等到结束，最长约 `holdMs`（默认 45 秒）。超时返回 task id，再用 `manage_task` + `Action=status` + `TaskId`。

## 代码大纲

`code_outline` 以零外部 LLM 调用的确定性方式提取文件或目录树符号结构，方便模型在读取整份大文件前先定位签名与行号区间。`.go` 文件使用标准库 `go/parser` AST 提取包名、类型/结构体/接口及函数/方法签名与 `Lstart-Lend` 行号范围（存在语法错误时自动回退行扫描）；Python、TypeScript/JavaScript、Rust、C/C++/Java/Kotlin/C#/Swift、Ruby、PHP、Shell 以及 Markdown 标题（自动跳过围栏代码块）均按确定性规则提取。单文件调用默认包含私有/未导出符号（`IncludePrivate: true`），目录遍历默认只展示导出/公开符号（`IncludePrivate: false`，`MaxDepth` 默认 4 / 上限 10，`MaxFiles` 默认 80 / 上限 300，自动跳过 `.git`、`node_modules`、`vendor`、`dist`、`build`、`target`、`.next`、`.venv`、`__pycache__`，单文件上限 2 MiB），并同样受工作区与敏感路径护栏约束。

## 会话内存与计划

`session_memory`（以及 `execute` 内的 `mem.*`）为每个会话作用域提供纯服务端内存草稿区（上限 64 个键、单值 256 KB、总计 2 MB；合法 JSON 原生保真存储，`mem.get` 可保留数值类型、布尔值、列表与字典键顺序），使大规模扫描的中间数据留在服务端，仅将精简摘要回传主对话上下文。`manage_plan` 用于在长对话中锚定分阶段计划（`Goal`、最多 25 个带 `pending` / `in_progress` / `done` / `skipped` / `failed` 状态与可选 `Note` 的 `Steps`，以及最多 25 条持久化关键结论 `Findings`）。两者均只驻留服务端内存、不污染工作区文件，并实时展示在 `/web` 审计页。

## 输出上限

单次工具回复截到 64 KB，并注明收窄查询。`workspace_context` 和 `list_skills` 的 JSON 更早截断，上限 56 KB（其中 `workspace_context` 单份约定正文最多内联 16 KB）。`code_outline` 输出上限为 48 KB，超限时会在末尾注明省略的文件数量。Code Mode 的日志不超过 8 KB，完成时的 `result` 不超过 24 KB，`error` 不超过 4 KB。结果被截会带 `truncated` 和 `truncation_note`；日志被截会带 `logs_truncated`。

## Code Mode

需要跨多文件批量探测或修改时用 `execute`，在内置独立 worker 里调 `tools.*`（支持 `read_file`、`write_file`、`edit_file`、`run_command`、`manage_task`、`list_dir`、`grep_search`、`find_by_name`、`code_outline`、`session_memory`、`manage_plan`）。每次 `await tools.*` 返回 `{"text": str, "isError": bool}`。服务端最多同时运行 6 个 `execute` worker；单次执行最多 64 次工具调用、通过 `await gather(...)` 最多 8 路并发在途工具调用、最多 256 次 `mem.*` 草稿区读写、最长运行 120 秒；禁止 `import`、私有属性访问和 `Confirm: true`。`await gather([c1, c2, ...])`（或 `await gather(c1, c2, return_exceptions=True, max_concurrency=4)`）通过多路复用 IPC 管道并行扇出 `tools.*` 与 `sleep` 调用，而用户自定义的 `async def` 协程仍在解释器单协程内顺序求值，避免数据竞争。内置 `mem` 模块（`mem.set(key, val)`、`mem.get(key, default=None)`、`mem.has(key)`、`mem.delete(key)`、`mem.keys()`、`mem.clear()`）可直接读写该会话的服务端草稿区，不占用 64 次工具调用配额。worker 是纯 Go 实现的子集解释器（不依赖 CPython，保持发布构建 `CGO_ENABLED=0`），支持允许的内置函数、推导式、`for`、`try`、f-string、`def` / `async def`、`await tools.*`、`await gather(...)` 和 `mem.*`；`class`、`with`、`match`、`yield`、海象赋值和装饰器会被拒绝；`re` 使用 Go 的 RE2 引擎，不支持反向引用和环视。后台任务在两次调用之间结束时，完成通知单独成一块文本，不拼进工具的 JSON 或文件正文，避免把载荷弄坏。

另见：[接法](./connect.zh.md) · [安全](./security.zh.md) · [命令行参考](./reference.zh.md)
