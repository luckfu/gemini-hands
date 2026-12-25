# CLI and configuration reference

<p>
  <a href="./reference.md">English</a> · <a href="./reference.zh.md">简体中文</a> · <a href="../README.md">README</a>
</p>

## Commands

```text
gemini-hands                 Open the UI. Create config if missing; start or edit if it exists
gemini-hands setup           Jump straight to the edit form
gemini-hands config          Show current config (same as config show)
gemini-hands config show
gemini-hands config path     Print ~/.gemini-hands/config.json
gemini-hands config set …    Change fields without rewriting everything
gemini-hands password        Print the owner password and copy it
gemini-hands url             Print the MCP URL for Gemini on the web
gemini-hands serve           Start HTTP. Opens the UI if config is missing
gemini-hands serve --setup   Edit config, then start
gemini-hands serve --stdio   Same as stdio
gemini-hands stop            Stop the running HTTP server
gemini-hands doctor          Check mode, URL, and tunnel
gemini-hands status          Same as doctor
gemini-hands stdio           Local subprocess; no config required
gemini-hands help            Long help, or `help stdio` / `help serve` / `help init` / `help config`
gemini-hands version         Print the version
gemini-hands init            Write a full config from flags (needs --connect)
```

When `config.json` already exists, `gemini-hands serve` starts the server and skips the setup UI. A bare `gemini-hands` or `gemini-hands serve --setup` opens it.

## Flags

`stdio` and `serve`:

| Flag | Meaning |
|---|---|
| `--workspace` | Workspace directory |
| `--hold-ms` | Wait before returning a background task id (default 45000) |
| `--audit-log` | JSONL audit path, or `off` / `none` |
| `--no-audit-log` | Disable JSONL audit logging |
| `--no-sandbox` | Disable Seatbelt / bubblewrap |
| `--sandbox-ro` | Extra read-only host path (repeatable) |
| `--sandbox-hide-secrets` | Opt-in: hide the real home and drop secret-like env names while the OS sandbox is active |
| `--yolo` | Disable confirmation prompts; keep OS sandbox and workspace limits |

`serve` also accepts:

| Flag | Meaning |
|---|---|
| `--port` | HTTP listen port (default 7676) |
| `--listen-host` | HTTP listen address |
| `--stdio` | Same as `gemini-hands stdio` |
| `--setup` | Open the setup UI, then start |
| `--cf-token` | Cloudflare Named Tunnel token (`CLOUDFLARE_TUNNEL_TOKEN`) |
| `--protocol` | `auto`, `http2`, or `quic` (`GEMINI_HANDS_TUNNEL_PROTOCOL`) |
| `--proxy` | Outbound proxy for `cloudflared` |
| `--bearer-token` | Static Bearer token accepted on `/mcp` alongside OAuth |

`init` accepts `--connect`, `--public-url`, `--port`, `--listen-host`, `--workspace`, `--language`, `--cf-token`, `--cf-token-stdin`, `--cf-protocol`, `--cf-proxy`, and `--bearer-token`.

`gemini-hands stdio --help` and `gemini-hands serve --help` print those flags.

`--no-sandbox` and `GEMINI_HANDS_NO_SANDBOX=1` turn the OS sandbox off and put the Confirm / Refuse guard back in charge. `--yolo` (or `GEMINI_HANDS_YOLO=1`) is opt-in. `--sandbox-hide-secrets` (or `GEMINI_HANDS_SANDBOX_HIDE_SECRETS=1`) is also opt-in and off by default. See [Security](./security.md).

```bash
gemini-hands setup
gemini-hands config set workspace ~/Documents/gemini-hands
gemini-hands config set connect=cloudflare
gemini-hands config set connect=tailscale
gemini-hands config set port=7676
gemini-hands config set public-url=https://space.example.com
gemini-hands config set workspace=~/project connect=local
gemini-hands config set language=zh
```

Keys for `config set`: `connect`, `port`, `workspace`, `public-url`, `listen-host`, `hold-ms`, `language`, `cf-token`, `cf-protocol`, `cf-proxy`, `bearer-token`. Switching `connect` clears the old public URL so Tailscale / Cloudflare can request a new one.

A running server does not pick up new config by itself:

```bash
gemini-hands stop
gemini-hands serve
```

One-shot write (replaces the whole file, does not merge):

```bash
gemini-hands init --connect cloudflare --port 7676 --workspace ~
gemini-hands init --connect public --public-url https://space.example.com --port 7676
```

## Configuration files

Files live in `~/.gemini-hands/` (`GEMINI_HANDS_HOME` overrides). If only `~/.gemini-space` exists, the first start renames it.

| File | Contents |
|---|---|
| `config.json` | Mode, port, workspace, public URL, language |
| `auth.json` | Owner password `ownerToken` |
| `oauth.json` | Persisted OAuth clients and tokens (survives restarts, mode `0600`) |
| `cloudflare.json` | Optional Cloudflare Named Tunnel token, protocol, proxy, and Bearer token (`0600`) |
| `http.json` | Running HTTP process (written on start, removed on exit) |
| `cloudflared.log` | Cloudflare tunnel log |
| `tailscale.log` | Funnel log |
| `audit.jsonl` | JSONL tool audit, mode `0600`. At 5 MiB it rotates to `audit.jsonl.1`. On by default |
| `requests.log` | Remote HTTP request log, mode `0600`. At 5 MiB it rotates to `requests.log.1`. Disable with `GEMINI_HANDS_REQUEST_LOG=0` |
| `bin/cloudflared` | Auto-downloaded or managed `cloudflared` binary |

| Field | Meaning | Default |
|---|---|---|
| `connect` | `local` / `tailscale` / `cloudflare` / `public` | required |
| `listenPort` | Local port | `7676` |
| `listenHost` | Usually omit. `public` defaults to `0.0.0.0`, others `127.0.0.1` | `null` |
| `publicBaseUrl` | HTTPS origin, no `/mcp`. Tailscale / Cloudflare may be empty | `null` |
| `workspace` | Starting directory for `run_command` | home |
| `holdMs` | How long to wait before returning a task id | `45000` (500–55000) |
| `language` | `zh` or `en` for UI and terminal copy | `en` |

The setup screen (`gemini-hands` / `setup`) can change mode, port, workspace, a fixed HTTPS origin, and **中文 / English**. The home screen shows the owner password. `serve` prints it every start.

## Environment

| Variable | Meaning |
|---|---|
| `GEMINI_HANDS_HOME` | Config directory, default `~/.gemini-hands` |
| `GEMINI_SPACE_HOME` | Same (old name) |
| `GEMINI_HANDS_LANG` | `zh` or `en`, overrides `language` in config |
| `GEMINI_HANDS_NO_SANDBOX` | `1` disables Seatbelt / bubblewrap and uses the Confirm guard |
| `GEMINI_HANDS_YOLO` | `1` opts into YOLO mode (disables MCP confirmation prompts and command approval guards; keeps OS sandbox and workspace limits) |
| `GEMINI_HANDS_SANDBOX_RO` | Extra read-only host paths for sandbox (path-list separated, same as `--sandbox-ro`) |
| `GEMINI_HANDS_SANDBOX_HIDE_SECRETS` | `1` opts in, while the OS sandbox is active, to hiding the real home and dropping secret-like environment variables (same as `--sandbox-hide-secrets`). Off by default. No effect on Windows or when the sandbox is off |
| `GEMINI_HANDS_AUDIT_LOG` | Audit JSONL path, or `off` / `none` to disable. Default `~/.gemini-hands/audit.jsonl` |
| `GEMINI_HANDS_REQUEST_LOG` | Set to `0`, `false`, `off`, or `no` to disable remote HTTP request logging |
| `GEMINI_HANDS_NO_LOGIN_PATH` | `1` skips probing the Unix login shell `PATH` for GUI launches |
| `GEMINI_HANDS_CLOUDFLARED` | Explicit path to the `cloudflared` binary |
| `GEMINI_HANDS_CLOUDFLARED_VERSION` | Override the pinned cloudflared download version |
| `GEMINI_HANDS_CLOUDFLARED_BASE_URL` | Override the cloudflared download base URL |
| `GEMINI_HANDS_TUNNEL_PROTOCOL` | Cloudflare tunnel protocol (`auto`, `http2`, `quic`) |
| `GEMINI_HANDS_TUNNEL_PROXY` | Proxy URL for Cloudflare tunnel traffic |
| `GEMINI_HANDS_BEARER_TOKEN` | Static Bearer token accepted on `/mcp` alongside OAuth |
| `CLOUDFLARE_TUNNEL_TOKEN` | Cloudflare Named Tunnel token override for `serve` |
| `HTTPS_PROXY` / `HTTP_PROXY` / `ALL_PROXY` | Fallback proxy for `cloudflared` when `GEMINI_HANDS_TUNNEL_PROXY` is unset |

## Process and ports

Only one HTTP listener. A second `serve` prints the live pid and URLs and exits.

If the preferred port is taken by something else, the next 30 ports are tried and the config is updated (`7676 is in use; using 7677 instead`). If the occupant is this same Gemini Hands process, it will not start a second copy.

`stop` sends SIGTERM. A Cloudflare quick tunnel dies with the process. Tailscale Funnel is node config and may still point at the old port until the next `serve`.

## Install notes

Linux binaries are statically linked (`CGO_ENABLED=0`) and do not depend on the system glibc. macOS binaries are unsigned; if Gatekeeper blocks one, run `xattr -d com.apple.quarantine ./gemini-hands`. On Windows, `run_command` uses `cmd.exe /C`.

## Development

```bash
go test ./...
make build
```

Module `github.com/luckfu/gemini-hands`, entry `cmd/gemini-hands`. HTTP uses the official Go MCP SDK (`github.com/modelcontextprotocol/go-sdk`) Streamable HTTP transport, and the setup TUI is built with Bubble Tea and Lip Gloss.

See also: [Connect](./connect.md) · [Tools](./tools.md) · [Security](./security.md)
