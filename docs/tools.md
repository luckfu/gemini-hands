# MCP tools

<p>
  <a href="./tools.md">English</a> · <a href="./tools.zh.md">简体中文</a> · <a href="../README.md">README</a>
</p>

Arguments are PascalCase. Paths must be absolute. There is no separate “open workspace” step. The server exposes 17 tools.

On initialize, the server adds a short index to `instructions` (refreshed dynamically for new sessions): the workspace root, `AGENTS.md` and `CLAUDE.md` when they exist, and each skill in `.agents/skills/*/SKILL.md` as `name — description — path`. Because MCP clients like Gemini cache `initialize` instructions and tool descriptions across edits, call `workspace_context` first when connecting in a session to get the live `AGENTS.md` / `CLAUDE.md` contents and current skills index. `SKILL.md` bodies are left for `read_file`. If only the skill index is needed, call `list_skills`.

| Tool | What it does |
|---|---|
| `read_file` | Read text (with 1-based line numbers, max 800 lines / 46080 bytes) or inline PNG/JPEG/GIF/WebP images up to 5 MB. A truncated reply names the next `ByteOffset` and, when the line window was also cut, the next `StartLine` |
| `write_file` | Create or overwrite a regular file inside `workspace`. Existing files need `Overwrite` or `Append` |
| `edit_file` | Replace exact `Target` with `Replacement` (requires unique match unless `ReplaceAll: true`) |
| `list_dir` | List a directory |
| `grep_search` | Search file contents; regex and case-insensitive flags |
| `find_by_name` | Glob filenames, e.g. `*.go` |
| `code_outline` | Deterministic structural outline (Go AST + Python, TS/JS, Rust, C/C++/Java/Kotlin/C#/Swift, Ruby, PHP, Shell, and Markdown headings with line ranges) for a file or directory without reading whole files (`MaxDepth`, `MaxFiles`, `IncludePrivate`) |
| `run_command` | Run zsh (falls back to `/bin/sh`) in the workspace, inside the OS sandbox when it is active. On Windows, uses `cmd.exe /C` with no sandbox. Non-daemons wait; timeout returns a task id |
| `manage_task` | `list` / `status` / `send_input` / `kill` background commands |
| `execute` | Code Mode snippet calling `await tools.*`, `await gather([...])` (up to 8 parallel tool calls per script), and `mem.set` / `mem.get` / `mem.has` / `mem.delete` / `mem.keys` / `mem.clear` (session scratchpad) in an isolated pure-Go worker |
| `poll_execution` | Wait on a running `execute` |
| `cancel_execution` | Cancel `execute` |
| `session_memory` | `get` / `set` / `delete` / `list` / `clear` server-side in-memory scratchpad (`Key`, `Value`; JSON or plain text, up to 64 keys / 256 KB per entry / 2 MB total per scope), shared with `mem.*` in `execute` |
| `manage_plan` | `set` / `get` / `clear` a session-scoped checklist (`Goal`, `Steps` with `pending`/`in_progress`/`done`/`skipped`/`failed`, and durable `Findings`, up to 25 each), rendered live on `/web` |
| `workspace_context` | Return live workspace root, inlined `AGENTS.md` / `CLAUDE.md` contents (up to 16 KB each, with `truncated`), and the up-to-date `.agents/skills/*/SKILL.md` index (without skill bodies) as JSON within 56 KB. Call first on session connect instead of relying on cached instructions |
| `list_skills` | Return the workspace skill index as JSON: each `.agents/skills/*/SKILL.md` name, one-line description, and absolute path, plus `AGENTS.md` / `CLAUDE.md` when present. File bodies are not included. The JSON stays within 56 KB; skills that do not fit move into `omitted` |
| `server_info` | Current mode and MCP URLs, plus `sandbox` (`seatbelt`, `bwrap`, or `none`). Does not read files |

Common `run_command` fields: `CommandLine`, `toolSummary`, `WaitMsBeforeAsync`, `IsDaemon`, `Confirm`.

Web search, a browser, cron, and a sub-agent swarm are out of scope.

## Initialize index

MCP `initialize` sends `instructions` that start with the tool guide, then `Workspace root:`, then `AGENTS.md` and `CLAUDE.md` when those files sit at the workspace root. Each convention line includes the absolute path and says to read the file before acting. Skills are indexed only from `<workspace>/.agents/skills/*/SKILL.md`. `.claude/skills`, `.opencode/skills`, and a top-level `skills/` directory are ignored. Each skill is one line, `name — description — path`, from YAML frontmatter. That frontmatter is untrusted: `name` and `description` are sanitized and length-limited, and file bodies are not copied into the instructions. Read a file later with `read_file`. The index is refreshed dynamically for new sessions whenever a convention file or `SKILL.md` mtime changes, so ordinary tool calls do not walk the skills directory again. The instruction text stays within 8 KB. The workspace root and convention files come first. If every skill does not fit, the text keeps the earliest names and ends with `… and M more skills, call list_skills`. `workspace_context` returns live `AGENTS.md` / `CLAUDE.md` contents (up to 16 KB per file) plus the current skills index within 56 KB JSON so clients with cached `initialize` metadata can load fresh project rules in one call; `list_skills` returns the body-free JSON index, at most 200 skills, and keeps that JSON within 56 KB by counting any overflow in `omitted`.

## Waiting

Non-daemon commands wait on the server up to `holdMs` (45s default). After that you get a task id; poll with `manage_task` + `Action=status` + `TaskId`.

## Code outline

`code_outline` maps out files or directory trees deterministically with zero external LLM calls so Gemini can locate symbols and line spans before reading whole files. Go files are parsed with `go/parser` AST (package name, types/structs/interfaces, and function/method signatures with `Lstart-Lend` ranges, falling back to a line scanner on syntax errors); Python, TypeScript/JavaScript, Rust, C/C++/Java/Kotlin/C#/Swift, Ruby, PHP, Shell, and Markdown headings (skipping fenced code blocks) are extracted deterministically. Single-file calls include unexported/private symbols by default (`IncludePrivate: true`), while directory walks default to exported/public symbols (`IncludePrivate: false`, `MaxDepth` default 4 / max 10, `MaxFiles` default 80 / max 300, skipping `.git`, `node_modules`, `vendor`, `dist`, `build`, `target`, `.next`, `.venv`, and `__pycache__`, up to 2 MiB per file) and respect workspace and sensitive-path boundaries.

## Session memory and plans

`session_memory` (and `mem.*` inside `execute`) gives each session scope an in-memory server-side scratchpad (up to 64 keys, 256 KB per value, 2 MB total; valid JSON is stored natively so `mem.get` preserves numbers, booleans, lists, and dict key order) so large intermediate scan results can stay on the server while only concise summaries enter chat context. `manage_plan` stores a staged checklist (`Goal`, up to 25 `Steps` with `pending` / `in_progress` / `done` / `skipped` / `failed` and optional `Note`, plus up to 25 durable `Findings`) to anchor multi-step investigations across long chats. Both live purely in server memory without touching workspace files and appear live on `/web`.

## Output caps

A single tool reply is cut at 64 KB, with a note to narrow the query. `workspace_context` and `list_skills` JSON are cut earlier, at 56 KB (and `workspace_context` inlines each convention file up to 16 KB). `code_outline` caps output at 48 KB and reports how many matched files were omitted. Code Mode keeps logs within 8 KB, a completed `result` within 24 KB, and an `error` within 4 KB. A cut result sets `truncated` and `truncation_note`; cut logs set `logs_truncated`.

## Code Mode

Use `execute` to inspect or touch many files from one isolated worker calling `tools.*` (`read_file`, `write_file`, `edit_file`, `run_command`, `manage_task`, `list_dir`, `grep_search`, `find_by_name`, `code_outline`, `session_memory`, `manage_plan`). Each `await tools.*` returns `{"text": str, "isError": bool}`. Up to 6 `execute` workers can run concurrently server-wide; each execution allows at most 64 tool calls, up to 8 concurrent in-flight tool calls via `await gather(...)`, up to 256 `mem.*` scratchpad operations, and a 120s timeout; `import`, private attributes, and `Confirm: true` are blocked. `await gather([c1, c2, ...])` (or `await gather(c1, c2, return_exceptions=True, max_concurrency=4)`) fans out `tools.*` and `sleep` calls in parallel over a multiplexed IPC pipe, while user-defined `async def` coroutines run sequentially on the interpreter to stay race-free. The built-in `mem` module (`mem.set(key, val)`, `mem.get(key, default=None)`, `mem.has(key)`, `mem.delete(key)`, `mem.keys()`, `mem.clear()`) reads and writes the session's server-side scratchpad without consuming the 64 tool-call budget. The worker is an embedded pure-Go interpreter (keeping release builds at `CGO_ENABLED=0` with no CPython dependency). It accepts the worker's safe builtins, comprehensions, `for`, `try`, f-strings, `def` / `async def`, `await tools.*`, `await gather(...)`, and `mem.*`. `class`, `with`, `match`, `yield`, walrus assignments, and decorators are rejected. `re` is Go's RE2 engine, so backreferences and look-around are not available. A background task that finishes between calls is returned as its own text block, separate from the tool's JSON or file text, so the payload stays valid.

See also: [Connect](./connect.md) · [Security](./security.md) · [CLI reference](./reference.md)
