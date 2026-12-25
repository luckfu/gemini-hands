# 安全、沙箱与 HTTP

<p>
  <a href="./security.md">English</a> · <a href="./security.zh.md">简体中文</a> · <a href="../README.zh.md">README</a>
</p>

## 工作目录

`workspace`（默认家目录）既是 `run_command` 的起始目录，也是所有文件与搜索工具的目录白名单。工作目录之外的路径（包括指向外部的符号链接）以及敏感凭据目录对文件工具拒绝。

敏感根路径包括 Gemini Hands 配置目录（默认 `~/.gemini-hands`），以及真实家目录下的：`~/.ssh`、`~/.gnupg`、`~/.aws`、`~/.kube`、`~/.docker`、`~/.gemini`、`~/.azure`、`~/.password-store`、`~/.config/gh`、`~/.config/gcloud`、`~/.config/configstore`、`~/.config/op`、`~/.local/share/keyrings`、`~/.netrc`、`~/.git-credentials`、`~/.pypirc`、`~/.npmrc`。

当 `sandbox` 为 `none`（Seatbelt 或 bubblewrap 不可用、处于嵌套沙箱，或使用了 `--no-sandbox` / `GEMINI_HANDS_NO_SANDBOX=1`）时，`run_command` 也会拒绝命令里写出的这些路径。沙箱开启时，`run_command` 运行在可写的虚拟 `$HOME` 中，只允许只读 `~/.ssh/config` 和 `known_hosts`；SSH 私钥与其他凭据/个人目录仍然被拦截。

## 会话隔离

某个 Gemini 会话写过的路径会被认领。另一个会话不能写该路径或其子路径。使用 OAuth 时，同一客户端的各个会话共享认领：Gemini 每批工具调用都会新开一个 MCP 会话且不关闭旧会话，按会话认领会挡住它自己后续的编辑。因此同一 Gemini 账号下的两个对话可以写同一批文件。未使用 OAuth 时（本机连接或 stdio），认领仍按 MCP 会话隔离。`session_memory`（`mem.*`）、`manage_plan` 以及 Code Mode 执行句柄（`poll_execution` / `cancel_execution`）同样遵循这一作用域规则——OAuth 同客户端跨批重连时自动保持状态，本机 HTTP 或 `stdio` 下按 MCP 会话严格隔离，并在会话空闲 2 小时后自动回收。

## 命令沙箱

macOS 上会先做一次短试跑探测 `sandbox-exec` 是否可用，通过后将 `run_command` 包进 Seatbelt（若宿主桌面客户端本身已在 macOS 沙箱内导致 `sandbox_apply: Operation not permitted`，则自动降级为 `sandbox: none`，避免报错中断）。Linux 上，若 `PATH` 里有 `bwrap` 且短探测成功，会包进 bubblewrap。此时 `server_info` 的 `sandbox` 为 `seatbelt`、`bwrap` 或 `none`。这不是封闭容器：

- **工作目录与虚拟 `$HOME`。** 工作区与一个随服务生命周期创建的隔离可写虚拟 `$HOME` 可写（已把 `XDG_*`、`GOCACHE`、npm/uv 缓存指过去，并在启动时拷贝无害的 git / ssh 客户端配置副本、退出时自动清理）；宿主机已有工具链目录（`~/go`、`~/.cargo`、`~/.rustup`）默认仍只读可用；开启 `--sandbox-hide-secrets` 后不再自动暴露。Linux 上 `/tmp` 也是独立的 tmpfs（`TMPDIR=/tmp`）。
- **Linux（`bwrap`）。** 把 `/` 只读绑定进去（`--ro-bind / /`），网络仍开放（没有 `--unshare-net`），挂载可写虚拟 `$HOME`，并遮蔽敏感凭据目录（含 `~/.ssh`）、个人目录（`~/Documents`、`~/Desktop`、`~/Downloads`，除非工作区就在里面）、shell 历史和审计日志；仅重新只读绑定安全的 SSH 元数据文件（`~/.ssh/config`、`known_hosts`、`known_hosts2`）以及 `--sandbox-ro` 显式放行的路径，保证 SSH Host 别名与 `ssh-agent` 可用，同时私钥不可读。
- **WSL。** 仅当主机是 WSL 时，bubblewrap 会在绑定工作区之前多加一组参数：在 `/mnt` 上挂 tmpfs，并传入 `--unsetenv WSL_INTEROP`。若 `/mnt/wsl/resolv.conf` 存在，则把它只读绑定回去，这样当 `/etc/resolv.conf` 指向该文件时 DNS 仍然可用。若 `/run/WSL` 是目录，则用 tmpfs 盖住它。`/mnt` 上的 tmpfs 会藏起 Windows 盘符；清掉 `WSL_INTEROP` 并盖住 `/run/WSL` 会切断 Windows 互操作，沙箱里的命令不能再启动 Windows `.exe`。工作区绑定发生在 `/mnt` tmpfs 之后，因此位于 `/mnt` 下的工作区（例如 `/mnt/c/...`）仍然可用。普通 Linux 不会加上这些参数。
- **macOS（`seatbelt`）。** 拒绝向工作区、虚拟 `$HOME`（`.ssh` 除外）和临时目录之外写入，同时拒绝读写凭据路径（含 `~/.ssh`）、个人目录（除非工作区在其中）、shell 历史及审计日志；精准放行 `~/.ssh/config` / `known_hosts` 单文件只读与 `--sandbox-ro` 路径只读，确保 SSH 私钥不可被读取或列目录。
- **可选：隐藏家目录与密钥环境变量（`--sandbox-hide-secrets`、`GEMINI_HANDS_SANDBOX_HIDE_SECRETS=1`）。** 默认关闭，只有传入该参数或把变量设为 `1` 才生效，并且只在操作系统沙箱开启时生效（Linux bubblewrap 或 macOS Seatbelt）。Windows 上，以及沙箱关闭时（`--no-sandbox`、`GEMINI_HANDS_NO_SANDBOX=1`，或 Seatbelt / bubblewrap 不可用），这个参数和变量会被接受，但不改变命令行为。开启后，`run_command` 读不到真实家目录里其余的文件，包括原本不在凭据黑名单上的文件，例如 `~/.config` 里的 token。Bubblewrap 会在绑定工作区之前在家目录上挂 tmpfs。在 WSL 上，如果家目录本来就在 `/mnt` 下面，则由那层 `/mnt` tmpfs 盖住，不再单独挂一次。Seatbelt 会拒绝读写该家目录，然后再把工作区重新放行。位于家目录里面的项目目录仍然可读可写。如果工作区*就是*家目录（这也是默认工作区），或者工作区包含家目录，则不会盖住家目录，否则工作区本身也不可用。虚拟 `$HOME`、拷进其中的 git / SSH 客户端文件、宿主机上只读的 `~/.ssh/config`、`known_hosts`、`known_hosts2`，以及每一条 `--sandbox-ro` / `GEMINI_HANDS_SANDBOX_RO` 路径都继续可用。SSH 私钥仍然不可读。家目录下的宿主机工具链目录（`~/go`、`~/.cargo`、`~/.rustup`）不再自动填进环境变量；命令还需要它们时请传 `--sandbox-ro`。若某条 `--sandbox-ro` 正好是家目录或家目录的上级，则这条显式放行优先，该目录树重新可读。同一模式还会在命令启动前丢掉从父进程继承的、名字看起来像密钥的环境变量。比较时不区分大小写，并按 `_` 分段。某一段等于或以这些词结尾时丢掉：`SECRET`、`SECRETS`、`TOKEN`、`TOKENS`、`PASSWORD`、`PASSWD`、`APIKEY`、`APIKEYS`、`CREDENTIAL`、`CREDENTIALS`（因此 `MYSECRET` 会丢掉，`TOKENIZERS` 不会）。某一段正好是 `PASS` 或 `PWD` 时也丢掉，但变量名本身是 `PWD` 或 `OLDPWD` 时保留。相邻两段构成 `API`+`KEY`/`KEYS`、`ACCESS`+`KEY`/`KEYS`、`PRIVATE`+`KEY`/`KEYS`、`ACCESS`/`SESSION`/`AUTH`+`TOKEN`/`TOKENS`，或 `CLIENT`+`SECRET`/`SECRETS` 时也丢掉。会被丢掉的例子：`OPENAI_API_KEY`、`AWS_SECRET_ACCESS_KEY`、`AWS_ACCESS_KEY_ID`、`AWS_SESSION_TOKEN`、`GITHUB_TOKEN`、`DATABASE_PASSWORD`。会保留的例子：`PATH`、`HOME`、`USER`、`SHELL`、`TERM`、`LANG`、`SSH_AUTH_SOCK`、`GOPATH`、`TOKENIZERS_PARALLELISM`。只看变量名，不看值，所以写在中性名字里的密码仍会保留。沙箱自己设置的变量（`HOME`、`PWD`、`PATH`、Linux 上的 `TMPDIR`，以及虚拟 `XDG_*` 目录）仍会设置。
- **降级与自定义只读。** Windows 以及 Seatbelt（含嵌套沙箱）或 `bwrap` 不可用的机器自动降级为 `sandbox: none` 并启用 `Confirm` 静态护栏。此时 `--sandbox-hide-secrets` 会被接受，但不改变命令行为。如需给特定工具额外放行宿主机只读配置目录，可重复传入 `--sandbox-ro <path>` 或设置 `GEMINI_HANDS_SANDBOX_RO`。

沙箱开着时，本机和 stdio 模式在破坏性命令之前不再要求 `Confirm`。命令会直接执行，只受上面的操作系统限制。远程 HTTP 即使开了沙箱，仍然要在 `/web` 上「批准一次」，再带 `Confirm: true`。`--no-sandbox` 或 `GEMINI_HANDS_NO_SANDBOX=1` 强制 `sandbox: none`。

如果服务进程自己的 `PATH` 只有系统目录（`/usr/bin`、`/bin`、`/usr/sbin`、`/sbin`），图形界面启动时常见这样，命令还会继承用户登录 shell 里的目录。`GEMINI_HANDS_NO_LOGIN_PATH=1` 跳过这次探测。

## 破坏性命令

这条拦截只在 `sandbox` 为 `none` 时生效。`rm -rf` 打到 `/`、`/*`、`~`、`*`，根目录/家目录上的递归 `chmod`/`chown`/`find -delete`，`mkfs` / `shutdown` / `reboot` / `dd`，以及破坏性 `git`（`reset --hard`、`clean -f`、`push --force`）会先拒绝。远程模式下必须由主人在 `/web` 审计页点击「批准一次」后再带 `Confirm: true` 重试；本机 / stdio 模式在对话确认后带 `Confirm: true` 重试。`Confirm` 不能用来逃出沙箱。

`--yolo`（或 `GEMINI_HANDS_YOLO=1`）默认不开启，显式开启后可免除客户端 `destructiveHint` 弹窗、本地 `Confirm` 拦截和远端 `/web` 命令审批，同时保留操作系统沙箱与工作区路径限制。MCP 的 ToolAnnotations 仅作为给客户端的参考提示，宿主客户端或其云端安全审查仍可能对个别高影响调用（如整文件覆盖）弹出一次性确认。

Windows 上 `run_command` 使用 `cmd.exe /C`（或 `ComSpec`），没有操作系统沙箱，因此这条护栏保持生效。控制台输出若不是 UTF-8，会按 OEM 代码页解码。

## 审计日志

工具调用追加到 `~/.gemini-hands/audit.jsonl`（可用 `--audit-log` 或 `GEMINI_HANDS_AUDIT_LOG` 改路径；`off` / `none` 或 `--no-audit-log` 关闭）。每行是 JSON，字段为 `ts`、`session`、`tool`、`args`、`output`、`isError`。文件权限 `0600`。满 5 MiB 改名为 `audit.jsonl.1` 再开新文件。参数截到 500 字，输出截到 1500 字。内存里的审计页仍只留最近 200 条。

## OAuth

`local` 和 `stdio` 默认不要求 OAuth，除非设置了静态 Bearer Token。远程接法启用动态客户端注册，并将客户端和令牌持久化在 `oauth.json`（`0600`）。主人密码只用于授权页。

远程服务上的 OAuth HTTP 路由：

- `GET /.well-known/oauth-authorization-server`
- `GET /.well-known/oauth-protected-resource`
- `GET /.well-known/oauth-protected-resource/mcp`
- `POST /register`
- `GET` / `POST /authorize`
- `POST /token`
- `POST /oauth/approve`

令牌端点客户端认证支持 `client_secret_basic`、`client_secret_post` 和 `none`。`/mcp` 需要 Bearer 访问令牌（或已配置的静态 Bearer Token）。未认证的 `/mcp` 返回 HTTP 401，并在 `WWW-Authenticate` 中指向受保护资源元数据。

## CORS

远程 `/mcp` 发送 `Access-Control-Allow-Origin: *`，允许 `GET, POST, DELETE, OPTIONS`。允许的请求头包括 `Authorization`、`Content-Type`、`Accept`、`MCP-Protocol-Version`、`Mcp-Session-Id`、`Last-Event-ID`。暴露的响应头是 `WWW-Authenticate` 和 `Mcp-Session-Id`。`connect=local` 不会给 `/mcp` 打开 CORS，避免任意网页读取本机回环 MCP 响应。

远程模式下，OAuth 元数据、`/register`、`/authorize`、`/token` 也会带 CORS 头。

## 请求日志

远程 HTTP 会把每个请求记一行到 stdout，并写入 `~/.gemini-hands/requests.log`（权限 `0600`，满 5 MiB 轮转到 `requests.log.1`）。令牌、密码和授权码会被抹掉。用 `GEMINI_HANDS_REQUEST_LOG=0` 关闭（也接受 `false`、`off`、`no`）。本机模式不会套这层请求日志。

## HTTP 路由

| 路径 | 作用 |
|---|---|
| `/mcp`、`/mcp/` | Streamable MCP |
| `/healthz` | 健康检查 JSON |
| `/web`、`/web/` | 审计页（主人密码） |
| `/web/login` | 审计页登录 |
| `/web/approve`、`/web/deny` | 破坏性命令批准或拒绝 |
| `/web/kill` | 停止后台命令 |
| `/icon.png`、`/icon.svg`、`/favicon.png`、`/favicon.ico` | 图标 |
| `/` | 部分 MCP 客户端会探测的远程根路径 |

另见：[接法](./connect.zh.md) · [工具](./tools.zh.md) · [命令行参考](./reference.zh.md)
