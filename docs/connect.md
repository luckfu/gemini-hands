# Connect Gemini Hands

<p>
  <a href="./connect.md">English</a> · <a href="./connect.zh.md">简体中文</a> · <a href="../README.md">README</a>
</p>

Gemini Hands always listens on this machine. Gemini on the web reaches it through HTTPS. Local clients can use `stdio` or `http://127.0.0.1:7676/mcp`.

<p align="center"><img src="./architecture.svg" alt="Gemini on the web reaches this computer over HTTPS. Gemini Hands listens locally and works with files and commands."></p>

<p align="center"><img src="./modes.svg" alt="local, tailscale, cloudflare, and public connection modes"></p>

Default port: `7676`. `public` listens on `0.0.0.0`; the other modes listen on `127.0.0.1` unless you set `listenHost`.

You do not need to buy a domain. Tailscale Funnel and Cloudflare quick tunnels already give Gemini an HTTPS hostname.

## Four connection modes

| Mode | `connect` | Gemini on the web | Who opens the tunnel |
|---|---|---|---|
| This machine only | `local` | cannot connect | none. Use `http://127.0.0.1:7676/mcp` or stdio |
| Tailscale Funnel | `tailscale` | `https://machine.ts.net/mcp` | `serve` runs `tailscale funnel --bg --yes <port>` |
| Cloudflare tunnel | `cloudflare` | `https://xxxx.trycloudflare.com/mcp` or your domain | `serve` runs `cloudflared` (quick or named tunnel) |
| Existing public HTTPS | `public` | your `https://domain/mcp` | your reverse proxy forwards 443 |

### local

For clients on this computer. No OAuth. Use it for the Gemini app, debugging, or `stdio`.

### tailscale

1. Install and sign in to the local Tailscale app ([downloads](https://tailscale.com/download)). Make sure the system tray / menu-bar icon shows **Connected**.
2. In [Tailscale Admin → DNS](https://login.tailscale.com/admin/dns), turn on **MagicDNS** and **HTTPS Certificates**.
3. **First-time Funnel browser approval.** Tailscale Funnel does not have a toggle on the DNS page. The first time Funnel is requested on your tailnet, `tailscale funnel` prints a one-time approval URL (`https://login.tailscale.com/f/funnel?node=...`) and waits until you open that link and click **Enable**.
   - If `serve` waits at `Enabling Tailscale Funnel…`, open the printed `https://login.tailscale.com/f/...` link, or run:

     ```bash
     tailscale funnel --bg --yes 7676
     ```

     ```powershell
     & "C:\Program Files\Tailscale\tailscale.exe" funnel --bg --yes 7676
     ```

4. Run `gemini-hands init --connect tailscale` then `gemini-hands serve`. Leave the public URL empty; Funnel is enabled on start. If `tailscale` is missing, `serve` prints install notes and exits.
5. The hostname is `https://<machine>.<tailnet>.ts.net` and stays stable across restarts.

Typical installs: macOS app or `brew install --cask tailscale`; Windows installer or `winget install Tailscale.Tailscale`; Linux distro package or `curl -fsSL https://tailscale.com/install.sh | sh`.

### cloudflare

`cloudflared` is resolved from `GEMINI_HANDS_CLOUDFLARED`, an optional bundled binary (`make build-bundled`), `~/.gemini-hands/bin/cloudflared`, `PATH`, or auto-downloaded with SHA256 verification on `serve`. Installing `cloudflared` on `PATH` is the simplest setup. Quick tunnels need no Cloudflare account and no purchased domain.

- **Quick Tunnel (`*.trycloudflare.com`)**:

  ```bash
  gemini-hands init --connect cloudflare
  gemini-hands serve
  ```

  `serve` prints the assigned public domain and `/mcp` URL. Gemini on the web must use the hostname printed **this** start.

- **Named Tunnel with your own domain and token (fixed URL)**:

  1. Create a tunnel in Cloudflare Zero Trust (**Networks → Tunnels**) and configure a **Public Hostname** pointing to `http://127.0.0.1:7676`.
  2. Save the tunnel token (stored in `~/.gemini-hands/cloudflare.json` with `0600` permissions) and start:

     ```bash
     gemini-hands init --connect cloudflare --cf-token <CF_TUNNEL_TOKEN>
     gemini-hands config set cf-token=<CF_TUNNEL_TOKEN> cf-protocol=http2 bearer-token=auto
     gemini-hands serve
     ```

- **Restricted networks and other MCP clients**: `serve` supports `--protocol auto|http2|quic` (`GEMINI_HANDS_TUNNEL_PROTOCOL`), `--proxy <url>` (`GEMINI_HANDS_TUNNEL_PROXY` / `HTTPS_PROXY` / `HTTP_PROXY` / `ALL_PROXY`), `--cf-token` (`CLOUDFLARE_TUNNEL_TOKEN`), and `--bearer-token <token|auto>` (`GEMINI_HANDS_BEARER_TOKEN`). Static Bearer auth is accepted on `/mcp` alongside OAuth 2.1. `init` and `config set` use `cf-protocol`, `cf-proxy`, `cf-token`, and `bearer-token`. Clear a saved token with `gemini-hands config set cf-token=` to return to trycloudflare.
- **External daemon**: If you run `cloudflared` yourself, leave `--cf-token` unset and set `publicBaseUrl` to `https://space.your.domain` so `serve` does not start another `cloudflared`.

A Named Tunnel that forwards HTTPS to `http://127.0.0.1:7676` still sends the public hostname in `Host`. Because the server listens on loopback, the MCP SDK answers a non-loopback `Host` with HTTP 403 unless allowlisted. Putting the public origin in config allowlists that hostname and port 443 only.

To leave the SDK check untouched, in Cloudflare Zero Trust edit the published application route, open Additional application settings → HTTP Settings, and set **HTTP Host Header** to `127.0.0.1:7676`.

Typical `cloudflared` installs: `brew install cloudflared`; `winget install Cloudflare.cloudflared` or the `.msi`; Debian/Ubuntu apt or a GitHub Releases `.deb`; other Linux, the matching GitHub Releases binary on `PATH`.

### public

Nginx, Caddy, or a cloud load balancer already terminates TLS. Gemini Hands listens on `0.0.0.0:<port>`. Config holds the HTTPS origin that already opens in a browser, without `/mcp`.

```bash
gemini-hands init --connect public --public-url https://space.example.com --port 7676
gemini-hands serve
```

## Connect Gemini on the web

```mermaid
sequenceDiagram
    participant You
    participant Hands as Gemini Hands
    participant Gemini as Gemini on the web
    You->>Hands: serve (Funnel or Cloudflare)
    Hands-->>You: https://host/mcp + owner password
    You->>Gemini: Custom connector URL, empty client id/secret
    Gemini->>Hands: OAuth register + authorize
    You->>Hands: paste owner password
    Hands-->>Gemini: code + tokens
    Gemini->>Hands: MCP tools
```

1. The server must be running.
2. Open [gemini.google.com/customize/connectors](https://gemini.google.com/customize/connectors) → **+ Custom**.
3. MCP Server URL is the output of `gemini-hands url`. It must start with `https://` and end with `/mcp`, for example:

   ```text
   https://macbook-air.your-tailnet.ts.net/mcp
   https://xxxx.trycloudflare.com/mcp
   ```

4. Leave **Client ID** and **Client Secret** empty. Dynamic client registration accepts Gemini’s `oauth-redirect*.googleusercontent.com` callbacks.
5. On the approve page, paste the owner password from the start log or `gemini-hands password`. It lives in `~/.gemini-hands/auth.json` as `ownerToken`. It is not your Google password.
6. After it connects, ordinary chat and Gemini Task can call tools. Select this connected app in the chat.

Google binds a connector by **hostname**. A second test connector on the same host can produce 401s. Use another hostname for parallel tests (for example `*.ts.net` vs `*.trycloudflare.com`).

A trycloudflare hostname changes every start; update the connector. A Tailscale Funnel hostname or a Cloudflare Named Tunnel stays stable.

## Local stdio

```bash
gemini-hands stdio
```

Protocol on stdout, human logs on stderr. If a config exists, `workspace` and `holdMs` are reused. Stderr also prints the workspace, the sandbox mode, the audit log path, and a ready-to-copy `mcpServers` JSON block.

## Audit page and icon

After a remote start:

- Audit: `https://hostname/web/` (owner password first; shows pending destructive command approvals, running background commands with stop buttons, active `manage_plan` checklists and findings, `session_memory` scratchpad summaries, and the latest 200 tool calls)
- Icon: `https://hostname/icon.png` (also `/icon.svg`, `/favicon.png`, `/favicon.ico`)

MCP `initialize` sends `title` and `icons`. Gemini’s custom-app UI may still show a default glyph; the files are served.

Health check: `GET /healthz`.

## Troubleshooting

| Symptom | What to do |
|---|---|
| Gemini asks for Client ID / Secret | Dynamic registration failed. Check `POST /register` in the server log or `~/.gemini-hands/requests.log`, that the process is up, and that the tunnel hostname is allowed |
| Authorize page: what to paste? | `gemini-hands password`, or the `Owner password:` line from `serve` |
| 401 after approve | A second connector on the same hostname, or a trycloudflare host that already rotated |
| POST /token is 400 after the password | Check that the OAuth client credentials match the registered client (both HTTP Basic and form-body client credentials are accepted) |
| POST /mcp is 403 through a named tunnel | The origin is loopback and `Host` is the public name. Set that origin in config, or set the tunnel HTTP Host Header to `127.0.0.1:<port>` |
| Connected, but no tools | In Gemini Web, select this connected app in the chat |
| `url` is only `http://127.0.0.1` | Remote mode has not started, or the tunnel is still coming up |
| Stuck at `Enabling Tailscale Funnel…` | Confirm Tailscale is signed in; enable MagicDNS and HTTPS Certificates; run `tailscale funnel --bg --yes 7676`, open the printed approval URL, and click **Enable** |
| Tailscale Funnel failed | Installed and signed in? Funnel / HTTPS certs on? On `PATH`? See `~/.gemini-hands/tailscale.log` |
| `tailscale` not found | Tailscale mode needs the `tailscale` binary. Install it, then `serve` again |
| trycloudflare timed out | `~/.gemini-hands/cloudflared.log`; the network must reach Cloudflare |
| Config changed but behavior did not | `gemini-hands stop && gemini-hands serve` |
| Port in use | Use the port printed at start, or `stop` then start |

```bash
gemini-hands doctor
curl -sS http://127.0.0.1:7676/healthz
curl -sS "$(gemini-hands url | sed 's|/mcp$||')/healthz"
```

See also: [Tools](./tools.md) · [Security](./security.md) · [CLI reference](./reference.md)
