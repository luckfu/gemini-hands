<p align="center">
  <img src="docs/icon.svg" width="112" height="112" alt="Gemini Hands 图标：海军蓝底上的金色手和星星">
</p>

<h1 align="center">Gemini Hands</h1>

<p align="center">
  <a href="./README.md">English</a> · <a href="./README.zh.md">简体中文</a>
</p>

<p align="center">
  给网页版 Gemini 用的本地 MCP：一个 Go 二进制，让 Gemini 能在这台电脑上读、搜、改文件并运行命令。
</p>

<p align="center">
  <img src="docs/gemini-hands-demo.gif" alt="Gemini Hands：启动本地服务，在 Gemini 中关联 MCP，并用网页操作本地文件" width="800" />
</p>

## 能做什么

- 在选定工作区里读、写、改、搜文件，并生成代码大纲
- 运行本机命令，并管理后台任务
- 文件工具限制在工作区内；本机支持时，`run_command` 走操作系统沙箱（macOS Seatbelt 或 Linux bubblewrap）；沙箱关闭时，破坏性命令要确认后才执行
- 单文件、跨平台 Go 二进制，无需额外运行时

## 三步上手

### 1. 下载或构建

从 [GitHub Releases](https://github.com/luckfu/gemini-hands/releases) 下载发布二进制：

| 机器 | 发布文件 |
|---|---|
| Linux x86_64 | `gemini-hands-linux-x86_64` |
| Linux aarch64 | `gemini-hands-linux-aarch64` |
| macOS Apple Silicon | `gemini-hands-macos-arm64` |
| macOS Intel | `gemini-hands-macos-amd64` |
| Windows x86_64 | `gemini-hands-windows-x86_64.exe` |

```bash
curl -fL -o gemini-hands "https://github.com/luckfu/gemini-hands/releases/latest/download/gemini-hands-linux-x86_64"
chmod +x gemini-hands
```

请按系统选择对应文件。macOS 若被 Gatekeeper 拦住未签名二进制：

```bash
xattr -d com.apple.quarantine ./gemini-hands
```

从源码构建（需要 Go 1.25+）：

```bash
git clone https://github.com/luckfu/gemini-hands.git
cd gemini-hands
make build
./bin/gemini-hands version
```

### 2. 启动并配置

**不必自己买域名。** 网页版 Gemini 需要 HTTPS 地址。Tailscale Funnel 和 Cloudflare 都能提供。

| 接法 | `connect` | 网页版 Gemini |
|---|---|---|
| Tailscale Funnel | `tailscale` | 固定的 `https://机器名.ts.net/mcp` |
| Cloudflare | `cloudflare` | 临时的 `https://xxxx.trycloudflare.com/mcp`（每次启动主机名会变）。Named Tunnel 可以固定地址 |
| 只给本机 | `local` | 连不过来。用 `http://127.0.0.1:7676/mcp` 或 stdio |
| 自己的 HTTPS 反代 | `public` | 你的 `https://域名/mcp` |

Cloudflare 临时隧道不需要 Cloudflare 账号。`serve` 会优先使用 `PATH` 上的 `cloudflared`；若缺失，可把经过 SHA256 校验的副本下载到 `~/.gemini-hands/bin`。把 `cloudflared` 装进 `PATH` 仍然最省事。

交互配置（还没有配置时会打开终端界面）：

```bash
gemini-hands serve
```

或用命令行写入配置再启动：

```bash
gemini-hands init --connect cloudflare
gemini-hands serve
```

启动日志会打印 MCP 地址和主人密码。之后可用 `gemini-hands url` 和 `gemini-hands password` 再看。

### 3. 接到网页版 Gemini

1. 保持 `gemini-hands serve` 在跑。
2. 打开 [gemini.google.com/customize/connectors](https://gemini.google.com/customize/connectors)，选 **+ Custom**。
3. 粘贴 MCP Server URL。必须以 `https://` 开头、以 `/mcp` 结尾，例如 `https://xxxx.trycloudflare.com/mcp`。
4. **Client ID** 和 **Client Secret** 留空。
5. 授权页粘贴主人密码：启动日志里那一行，或 `gemini-hands password`。它在 `~/.gemini-hands/auth.json`，不是 Google 账号密码。
6. 连上之后，在 Gemini 对话里选中这个应用，工具才会被调用。

trycloudflare 每次启动主机名都会变，需要改 Connector。Tailscale Funnel 和 Cloudflare Named Tunnel 可以长期固定。详见 [docs/connect.zh.md](docs/connect.zh.md)。

## 本机 MCP 客户端（stdio 模式）

给 Gemini 桌面端、编辑器或任意本机 MCP 客户端。不监听端口，也不必先写配置：

```bash
gemini-hands stdio --workspace /abs/path/to/project
```

```json
{
  "mcpServers": {
    "gemini-hands": {
      "command": "gemini-hands",
      "args": ["stdio", "--workspace", "/abs/path/to/project"]
    }
  }
}
```

协议走 stdout，给人看的日志在 stderr。

## 常用命令与常用开关

```text
gemini-hands                 打开界面。没有配置就新建
gemini-hands serve           按 ~/.gemini-hands/config.json 启动 HTTP
gemini-hands stop            停掉正在跑的 HTTP
gemini-hands setup           在终端界面改配置
gemini-hands init --connect cloudflare
gemini-hands config set connect=tailscale
gemini-hands url             打印 HTTPS MCP 地址
gemini-hands password        打印主人密码
gemini-hands doctor          检查接法、地址、隧道
gemini-hands stdio           本机 MCP，走 stdin/stdout
gemini-hands help serve      serve 的参数（还有 help stdio、help init）
```

`serve` 和 `stdio` 可加 `--workspace`、`--hold-ms`、`--audit-log` / `--no-audit-log`、`--no-sandbox`、`--sandbox-ro`、`--sandbox-hide-secrets`、`--yolo`。`serve` 还可加 `--port`、`--listen-host`、`--setup`、`--stdio`、`--cf-token`、`--protocol`、`--proxy`、`--bearer-token`。

常用环境变量：`GEMINI_HANDS_HOME`、`GEMINI_HANDS_LANG`、`GEMINI_HANDS_NO_SANDBOX=1`、`GEMINI_HANDS_YOLO=1`、`GEMINI_HANDS_REQUEST_LOG=0`（关闭远程 HTTP 请求日志 `~/.gemini-hands/requests.log`）。完整列表见 [docs/reference.zh.md](docs/reference.zh.md)。

日常：

```bash
gemini-hands serve      # 启动
gemini-hands stop       # 停止
gemini-hands setup      # 改配置
gemini-hands doctor     # 自检
gemini-hands config set language=zh    # 界面语言；默认英文
```

正在跑的服务不会自己吃到新配置，需要先 `stop` 再 `serve`。Linux 发布二进制静态链接（`CGO_ENABLED=0`），不依赖系统 glibc。

## 常见问题速查表

| 现象 | 处理 |
|---|---|
| 网页版 Gemini 连不上或超时 | 确认 `serve` 在跑。粘贴这次启动打印的地址（`gemini-hands url`），必须是 `https://…/mcp`。再跑 `gemini-hands doctor`。Cloudflare 看 `~/.gemini-hands/cloudflared.log` |
| 忘了主人密码 | `gemini-hands password`，或启动日志 `Owner password:` /「主人密码:」。它是 `~/.gemini-hands/auth.json` 里的 `ownerToken` |
| 端口被占 | `serve` 会往后试最多 30 个端口并打印实际端口。或先 `gemini-hands stop` 再启动 |
| 命令被拦住 | 若 `server_info` 为 `sandbox: none`，在对话里确认后带 `Confirm: true` 重试。远程模式还要在 `/web` 点「批准一次」。`--yolo` / `GEMINI_HANDS_YOLO=1` 会跳过这些确认，同时保留操作系统沙箱和工作区限制 |
| Linux 上 `sandbox` 为 `none` | 安装 `bubblewrap`，让 `bwrap` 出现在 `PATH`，然后重启。用户命名空间受限时探测也会失败 |
| macOS Gatekeeper 隔离 | `xattr -d com.apple.quarantine ./gemini-hands` |
| Windows 控制台 / 护栏 | `run_command` 使用 `cmd.exe /C`。没有操作系统沙箱，破坏性命令护栏保持开启。控制台输出若不是 UTF-8，会按 OEM 代码页解码 |

更多情况见 [docs/connect.zh.md](docs/connect.zh.md#排错)。

## 进阶文档

| 文档 | 内容 |
|---|---|
| [接到 Gemini](docs/connect.zh.md) | 四种接法、Tailscale Funnel 首次授权、Cloudflare 临时/命名隧道、Gemini Connector 说明、审计页 |
| [工具](docs/tools.zh.md) | 完整 MCP 工具目录、Code Mode、会话内存、计划、工作区索引 |
| [安全](docs/security.zh.md) | 工作区隔离、Seatbelt / bubblewrap / WSL、隐藏家目录与密钥的可选开关、破坏性命令护栏、OAuth、CORS、请求日志 |
| [命令行参考](docs/reference.zh.md) | 命令、参数、配置字段、环境变量、进程和端口 |

英文版：[connect.md](docs/connect.md) · [tools.md](docs/tools.md) · [security.md](docs/security.md) · [reference.md](docs/reference.md)

## 许可证

[MIT](LICENSE)
