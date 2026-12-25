# 命令行与配置参考

<p>
  <a href="./reference.md">English</a> · <a href="./reference.zh.md">简体中文</a> · <a href="../README.zh.md">README</a>
</p>

## 命令

```text
gemini-hands                 打开界面。没有配置就新建；有配置则启动或修改
gemini-hands setup           直接进入修改
gemini-hands config          查看当前配置（同 config show）
gemini-hands config show
gemini-hands config path     打印 ~/.gemini-hands/config.json
gemini-hands config set …    改单项，不必重写全部
gemini-hands password        打印主人密码并复制到剪贴板
gemini-hands url             打印网页版 Gemini 要填的 MCP 地址
gemini-hands serve           按配置启动。没有配置就先打开界面
gemini-hands serve --setup   先改配置再启动
gemini-hands serve --stdio   同 stdio
gemini-hands stop            停掉正在跑的 HTTP
gemini-hands doctor          检查接法、地址、隧道
gemini-hands status          同 doctor
gemini-hands stdio           本机子进程，不必先配置
gemini-hands help            长帮助，或 `help stdio` / `help serve` / `help init` / `help config`
gemini-hands version         打印版本
gemini-hands init            用参数写一整份配置（需要 --connect）
```

`config.json` 已经存在时，`gemini-hands serve` 直接启动，不打开设置界面。单独的 `gemini-hands` 或 `gemini-hands serve --setup` 才会打开。

## 参数

`stdio` 和 `serve`：

| 参数 | 含义 |
|---|---|
| `--workspace` | 工作目录 |
| `--hold-ms` | 返回后台 task id 前最多等待的毫秒数（默认 45000） |
| `--audit-log` | JSONL 审计路径，或 `off` / `none` |
| `--no-audit-log` | 关闭 JSONL 审计 |
| `--no-sandbox` | 关闭 Seatbelt / bubblewrap |
| `--sandbox-ro` | 额外只读放行的宿主机路径（可重复） |
| `--sandbox-hide-secrets` | 可选：操作系统沙箱开启时隐藏真实家目录并丢掉名字像密钥的环境变量 |
| `--yolo` | 关闭确认提示；保留操作系统沙箱和工作区限制 |

`serve` 还可加：

| 参数 | 含义 |
|---|---|
| `--port` | HTTP 监听端口（默认 7676） |
| `--listen-host` | HTTP 监听地址 |
| `--stdio` | 同 `gemini-hands stdio` |
| `--setup` | 先打开设置界面再启动 |
| `--cf-token` | Cloudflare 命名隧道 Token（`CLOUDFLARE_TUNNEL_TOKEN`） |
| `--protocol` | `auto`、`http2` 或 `quic`（`GEMINI_HANDS_TUNNEL_PROTOCOL`） |
| `--proxy` | `cloudflared` 出站代理 |
| `--bearer-token` | 除 OAuth 外在 `/mcp` 上接受的静态 Bearer Token |

`init` 接受 `--connect`、`--public-url`、`--port`、`--listen-host`、`--workspace`、`--language`、`--cf-token`、`--cf-token-stdin`、`--cf-protocol`、`--cf-proxy`、`--bearer-token`。

`gemini-hands stdio --help` 和 `gemini-hands serve --help` 会列出这些参数。

`--no-sandbox` 和 `GEMINI_HANDS_NO_SANDBOX=1` 关掉操作系统沙箱，改回 Confirm / 拒绝拦截。`--yolo`（或 `GEMINI_HANDS_YOLO=1`）默认关闭。`--sandbox-hide-secrets`（或 `GEMINI_HANDS_SANDBOX_HIDE_SECRETS=1`）同样默认关闭。见 [安全](./security.zh.md)。

```bash
gemini-hands setup
gemini-hands config set workspace ~/Documents/gemini-hands
gemini-hands config set connect=cloudflare
gemini-hands config set connect=tailscale
gemini-hands config set port=7676
gemini-hands config set public-url=https://space.example.com
gemini-hands config set workspace=~/项目 connect=local
gemini-hands config set language=zh
```

`config set` 可写：`connect`、`port`、`workspace`、`public-url`、`listen-host`、`hold-ms`、`language`、`cf-token`、`cf-protocol`、`cf-proxy`、`bearer-token`。切换接法会清掉旧公网地址，让 Tailscale / Cloudflare 重新开通。

正在跑的服务不会自己吃到新配置：

```bash
gemini-hands stop
gemini-hands serve
```

一次性写入（覆盖整份，不是合并）：

```bash
gemini-hands init --connect cloudflare --port 7676 --workspace ~
gemini-hands init --connect public --public-url https://space.example.com --port 7676
```

## 配置文件

文件在 `~/.gemini-hands/`（`GEMINI_HANDS_HOME` 可改）。若只有旧的 `~/.gemini-space`，第一次启动会改名。

| 文件 | 内容 |
|---|---|
| `config.json` | 接法、端口、工作目录、公网地址、语言 |
| `auth.json` | 主人密码 `ownerToken` |
| `oauth.json` | 持久化的 OAuth 客户端和令牌（重启不掉线，`0600` 权限） |
| `cloudflare.json` | 可选的 Cloudflare 命名隧道 Token、协议、代理与 Bearer Token（`0600` 权限） |
| `http.json` | 正在跑的 HTTP 进程（启动时写，退出时删） |
| `cloudflared.log` | Cloudflare 隧道日志 |
| `tailscale.log` | Funnel 日志 |
| `audit.jsonl` | 工具调用的 JSONL 审计，权限 `0600`。满 5 MiB 轮转到 `audit.jsonl.1`。默认开启 |
| `requests.log` | 远程 HTTP 请求日志，权限 `0600`。满 5 MiB 轮转到 `requests.log.1`。用 `GEMINI_HANDS_REQUEST_LOG=0` 关闭 |
| `bin/cloudflared` | 自动下载或托管的 `cloudflared` 二进制 |

| 字段 | 含义 | 默认 |
|---|---|---|
| `connect` | `local` / `tailscale` / `cloudflare` / `public` | 必填 |
| `listenPort` | 本机端口 | `7676` |
| `listenHost` | 一般不用填。`public` 默认 `0.0.0.0`，其余 `127.0.0.1` | `null` |
| `publicBaseUrl` | https 根地址，不要带 `/mcp`。Tailscale / Cloudflare 可留空 | `null` |
| `workspace` | `run_command` 的起始目录 | 家目录 |
| `holdMs` | 返回 task id 前最多等多少毫秒 | `45000`（500–55000） |
| `language` | 界面语言 `zh` 或 `en` | `en` |

界面（`gemini-hands` / `setup`）顶部可选 **中文 / English**。首页会显示主人密码。`serve` 每次启动也会打印。

## 环境变量

| 变量 | 含义 |
|---|---|
| `GEMINI_HANDS_HOME` | 配置目录，默认 `~/.gemini-hands` |
| `GEMINI_SPACE_HOME` | 同上（旧名） |
| `GEMINI_HANDS_LANG` | `zh` 或 `en`，覆盖配置里的语言 |
| `GEMINI_HANDS_NO_SANDBOX` | 设为 `1` 时关闭 Seatbelt / bubblewrap，改用 Confirm 拦截 |
| `GEMINI_HANDS_YOLO` | 设为 `1` 时显式开启 YOLO 模式（关闭 MCP 工具确认弹窗与命令审批拦截，保留 OS 沙箱与工作区限制） |
| `GEMINI_HANDS_SANDBOX_RO` | 额外只读放行给沙箱的宿主机路径（按路径分隔符拼接，等同 `--sandbox-ro`） |
| `GEMINI_HANDS_SANDBOX_HIDE_SECRETS` | 设为 `1` 时，在操作系统沙箱开启的前提下隐藏真实家目录并丢掉名字像密钥的环境变量（等同 `--sandbox-hide-secrets`）。默认关闭。Windows 上或沙箱关闭时无效 |
| `GEMINI_HANDS_AUDIT_LOG` | 审计 JSONL 路径，或 `off` / `none` 关闭。默认 `~/.gemini-hands/audit.jsonl` |
| `GEMINI_HANDS_REQUEST_LOG` | 设为 `0`、`false`、`off` 或 `no` 时关闭远程 HTTP 请求日志 |
| `GEMINI_HANDS_NO_LOGIN_PATH` | 设为 `1` 时不为图形界面启动去探测 Unix 登录 shell 的 `PATH` |
| `GEMINI_HANDS_CLOUDFLARED` | 显式指定 `cloudflared` 二进制路径 |
| `GEMINI_HANDS_CLOUDFLARED_VERSION` | 覆盖固定的 cloudflared 下载版本 |
| `GEMINI_HANDS_CLOUDFLARED_BASE_URL` | 覆盖 cloudflared 下载根地址 |
| `GEMINI_HANDS_TUNNEL_PROTOCOL` | Cloudflare 隧道协议（`auto` / `http2` / `quic`） |
| `GEMINI_HANDS_TUNNEL_PROXY` | Cloudflare 隧道使用的代理 URL |
| `GEMINI_HANDS_BEARER_TOKEN` | 除 OAuth 外在 `/mcp` 上接受的静态 Bearer Token |
| `CLOUDFLARE_TUNNEL_TOKEN` | `serve` 时覆盖 Cloudflare 命名隧道 Token |
| `HTTPS_PROXY` / `HTTP_PROXY` / `ALL_PROXY` | 未设置 `GEMINI_HANDS_TUNNEL_PROXY` 时，`cloudflared` 使用的回退代理 |

## 进程和端口

同一时间只跑一份 HTTP。再执行 `serve` 会打印已有 pid 和地址然后退出。

首选端口被别的程序占用时，会从该端口起往后找（最多 30 个），写入配置并打印换端口。若占用者就是自己这份进程，则不会再启一份。

`stop` 发 SIGTERM。Cloudflare 临时隧道随进程退出；Tailscale Funnel 是节点配置，下次 `serve` 会按新端口再开通。

## 安装说明

Linux 二进制静态链接（`CGO_ENABLED=0`），不依赖系统 glibc。macOS 二进制没有签名；若被 Gatekeeper 拦住，执行 `xattr -d com.apple.quarantine ./gemini-hands`。Windows 上 `run_command` 使用 `cmd.exe /C`。

## 开发

```bash
go test ./...
make build
```

Go 模块 `github.com/luckfu/gemini-hands`，入口 `cmd/gemini-hands`。HTTP 使用官方 Go MCP SDK（`github.com/modelcontextprotocol/go-sdk`）的 Streamable HTTP 传输；终端设置界面使用 Bubble Tea 和 Lip Gloss 构建。

另见：[接法](./connect.zh.md) · [工具](./tools.zh.md) · [安全](./security.zh.md)
