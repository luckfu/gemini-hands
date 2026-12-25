<p align="center">
  <img src="docs/icon.svg" width="112" height="112" alt="Gemini Hands icon: a gold hand and spark on navy">
</p>

<h1 align="center">Gemini Hands</h1>

<p align="center">
  <a href="./README.md">English</a> · <a href="./README.zh.md">简体中文</a>
</p>

<p align="center">
  Local MCP hands for Gemini on the web: one Go binary that lets Gemini read, search, and edit files and run commands on this computer.
</p>

<p align="center">
  <img src="docs/gemini-hands-demo-en.gif" alt="Gemini Hands: start the local server, connect MCP in Gemini, and operate local files from the web" width="800" />
</p>

## What it does

- Read, write, edit, search, and outline files in a chosen workspace
- Run local commands and manage background tasks
- Keep file tools inside the workspace, wrap `run_command` in an OS sandbox when the machine supports it (macOS Seatbelt or Linux bubblewrap), and refuse destructive commands until you confirm when that sandbox is off
- Ship as a single cross-platform Go binary with no extra runtime

## Quick Start (3 Steps)

### 1. Download or build

Download a release binary from [GitHub Releases](https://github.com/luckfu/gemini-hands/releases):

| Machine | Release asset |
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

Pick the matching asset for your OS. On macOS, if Gatekeeper blocks the unsigned binary:

```bash
xattr -d com.apple.quarantine ./gemini-hands
```

Build from source (Go 1.25+):

```bash
git clone https://github.com/luckfu/gemini-hands.git
cd gemini-hands
make build
./bin/gemini-hands version
```

### 2. Start and configure

**You do not need to buy a domain.** Gemini on the web needs an HTTPS URL. Tailscale Funnel and Cloudflare can provide one.

| Mode | `connect` | Gemini on the web |
|---|---|---|
| Tailscale Funnel | `tailscale` | Fixed `https://machine.ts.net/mcp` |
| Cloudflare | `cloudflare` | Temporary `https://xxxx.trycloudflare.com/mcp` (hostname changes each start). A Named Tunnel can keep a stable URL |
| This machine only | `local` | Cannot connect. Use `http://127.0.0.1:7676/mcp` or stdio |
| Your HTTPS proxy | `public` | Your `https://domain/mcp` |

Cloudflare quick tunnels need no Cloudflare account. `serve` uses `cloudflared` from `PATH` when it is installed, and can download a SHA256-verified copy into `~/.gemini-hands/bin` if it is missing. Installing `cloudflared` on `PATH` is still the simplest setup.

Interactive setup (opens a terminal UI when no config exists):

```bash
gemini-hands serve
```

Or write config from the CLI, then start:

```bash
gemini-hands init --connect cloudflare
gemini-hands serve
```

Startup prints the MCP URL and the owner password. Check them later with `gemini-hands url` and `gemini-hands password`.

### 3. Connect to Gemini on the web

1. Keep `gemini-hands serve` running.
2. Open [gemini.google.com/customize/connectors](https://gemini.google.com/customize/connectors) and choose **+ Custom**.
3. Paste the MCP Server URL. It must start with `https://` and end with `/mcp`, for example `https://xxxx.trycloudflare.com/mcp`.
4. Leave **Client ID** and **Client Secret** blank.
5. On the authorize page, paste the owner password from the start log or `gemini-hands password`. That password lives in `~/.gemini-hands/auth.json`; it is not your Google password.
6. After it connects, select this app in the Gemini chat so tools can run.

A trycloudflare hostname changes every start; update the connector. Tailscale Funnel and a Cloudflare Named Tunnel stay stable. Details: [docs/connect.md](docs/connect.md).

## Local MCP clients (stdio mode)

For Gemini Desktop, an editor, or any local MCP client. No port and no prior config:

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

Protocol traffic uses stdout; human logs use stderr.

## Common commands and flags

```text
gemini-hands                 Open the UI. Create config if missing
gemini-hands serve           Start HTTP from ~/.gemini-hands/config.json
gemini-hands stop            Stop the running HTTP server
gemini-hands setup           Edit config in the terminal UI
gemini-hands init --connect cloudflare
gemini-hands config set connect=tailscale
gemini-hands url             Print the HTTPS MCP URL
gemini-hands password        Print the owner password
gemini-hands doctor          Check mode, URL, and tunnel
gemini-hands stdio           Local MCP over stdin/stdout
gemini-hands help serve      Flags for serve (also: help stdio, help init)
```

`serve` and `stdio` accept `--workspace`, `--hold-ms`, `--audit-log` / `--no-audit-log`, `--no-sandbox`, `--sandbox-ro`, `--sandbox-hide-secrets`, and `--yolo`. `serve` also accepts `--port`, `--listen-host`, `--setup`, `--stdio`, `--cf-token`, `--protocol`, `--proxy`, and `--bearer-token`.

Useful environment variables: `GEMINI_HANDS_HOME`, `GEMINI_HANDS_LANG`, `GEMINI_HANDS_NO_SANDBOX=1`, `GEMINI_HANDS_YOLO=1`, `GEMINI_HANDS_REQUEST_LOG=0` (disable remote HTTP request logging to `~/.gemini-hands/requests.log`). Full list: [docs/reference.md](docs/reference.md).

Day to day:

```bash
gemini-hands serve      # start
gemini-hands stop       # stop
gemini-hands setup      # edit config
gemini-hands doctor     # check the tunnel
gemini-hands config set language=zh    # UI language; English is the default
```

A running server does not pick up config changes until you `stop` and `serve` again. Linux release binaries are statically linked (`CGO_ENABLED=0`).

## Troubleshooting

| Symptom | What to try |
|---|---|
| Gemini on the web cannot connect, or times out | Confirm `serve` is running. Paste the URL from this start (`gemini-hands url`). It must be `https://…/mcp`. Run `gemini-hands doctor`. For Cloudflare, read `~/.gemini-hands/cloudflared.log` |
| Forgot the owner password | `gemini-hands password`, or the `Owner password:` line from `serve`. It is `ownerToken` in `~/.gemini-hands/auth.json` |
| Port in use | `serve` tries the next ports (up to 30) and prints the one it chose. Or `gemini-hands stop` and start again |
| Command blocked | If `server_info` reports `sandbox: none`, confirm in chat and retry with `Confirm: true`. Remote mode also needs **Approve once** on `/web`. `--yolo` / `GEMINI_HANDS_YOLO=1` skips those prompts and keeps the OS sandbox and workspace limits |
| Linux `sandbox` is `none` | Install `bubblewrap` so `bwrap` is on `PATH`, then restart. User-namespace restrictions can also fail the probe |
| macOS Gatekeeper quarantine | `xattr -d com.apple.quarantine ./gemini-hands` |
| Windows console / guard | `run_command` uses `cmd.exe /C`. There is no OS sandbox, so the destructive-command guard stays on. Console output is decoded from the OEM code page when it is not UTF-8 |

More cases: [docs/connect.md](docs/connect.md#troubleshooting).

## Detailed documentation

| Doc | Contents |
|---|---|
| [Connect Gemini](docs/connect.md) | Four connection modes, Tailscale Funnel first-time approval, Cloudflare quick/named tunnels, Gemini connector notes, audit page |
| [Tools](docs/tools.md) | Full MCP tool catalog, Code Mode, session memory, plans, workspace index |
| [Security](docs/security.md) | Workspace isolation, Seatbelt / bubblewrap / WSL, home-secrets opt-in, destructive-command guard, OAuth, CORS, request logging |
| [CLI reference](docs/reference.md) | Commands, flags, config schema, environment variables, process and ports |

Chinese copies: [connect.zh.md](docs/connect.zh.md) · [tools.zh.md](docs/tools.zh.md) · [security.zh.md](docs/security.zh.md) · [reference.zh.md](docs/reference.zh.md)

## License

[MIT](LICENSE)
