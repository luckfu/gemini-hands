# Security, sandbox, and HTTP

<p>
  <a href="./security.md">English</a> · <a href="./security.zh.md">简体中文</a> · <a href="../README.md">README</a>
</p>

## Workspace

`workspace` (home by default) is both the starting directory for `run_command` and the directory allowlist for all file and search tools. Paths outside `workspace` (including symlinks pointing outside) and sensitive credential directories are denied for file tools.

Sensitive roots include the Gemini Hands config directory (`~/.gemini-hands` by default) and, under the real home: `~/.ssh`, `~/.gnupg`, `~/.aws`, `~/.kube`, `~/.docker`, `~/.gemini`, `~/.azure`, `~/.password-store`, `~/.config/gh`, `~/.config/gcloud`, `~/.config/configstore`, `~/.config/op`, `~/.local/share/keyrings`, `~/.netrc`, `~/.git-credentials`, `~/.pypirc`, and `~/.npmrc`.

When `sandbox` is `none` (Seatbelt or bubblewrap unavailable, nested sandbox, or `--no-sandbox` / `GEMINI_HANDS_NO_SANDBOX=1`), `run_command` also refuses those paths when a command names them. With the sandbox on, `run_command` runs with a writable virtual `$HOME` and can read `~/.ssh/config` and `known_hosts` only; SSH private keys and other credential/personal paths stay blocked.

## Session isolation

A Gemini session that wrote a path claims it. Another session cannot write that path or a child of it. Over OAuth, sessions of the same client share their claims: Gemini opens a new MCP session for each batch of tool calls and leaves the old ones open, so per-session claims would block its own later edits. Two conversations under the same Gemini account can therefore write the same files. Without OAuth (local connections or stdio), claims stay per MCP session. `session_memory` (`mem.*`), `manage_plan`, and Code Mode execution handles (`poll_execution` / `cancel_execution`) follow this exact same scope—persisting across MCP session batches for the same OAuth client while staying isolated per MCP session on local HTTP or `stdio`—and expire after 2 hours of session inactivity.

## Command sandbox

On macOS, `run_command` is wrapped in Seatbelt (`sandbox-exec`) after a short probe confirms it can apply policies (so running inside an already-sandboxed desktop app automatically falls back to `sandbox: none` instead of failing with `sandbox_apply: Operation not permitted`). On Linux, it is wrapped in bubblewrap when `bwrap` is on `PATH` and a short probe succeeds. `server_info` then reports `sandbox` as `seatbelt`, `bwrap`, or `none`. The sandbox is not a closed container:

- **Workspace and virtual `$HOME`.** The workspace and an isolated per-server virtual `$HOME` (with `XDG_*`, `GOCACHE`, npm/uv cache dirs redirected inside, plus harmless git/ssh-client configs copied at startup and cleaned on exit) are writable. Existing host toolchain dirs (`~/go`, `~/.cargo`, `~/.rustup`) remain readable unless `--sandbox-hide-secrets` is on. On Linux, `/tmp` is also a fresh isolated tmpfs (`TMPDIR=/tmp`).
- **Linux (`bwrap`).** Bind-mounts `/` read-only (`--ro-bind / /`) with open network (`--unshare-net` is omitted), binds the writable virtual `$HOME`, and masks sensitive credential directories (including `~/.ssh`), personal folders (`~/Documents`, `~/Desktop`, `~/Downloads`, unless the workspace sits inside them), shell histories, and the audit log. Safe SSH client metadata (`~/.ssh/config`, `known_hosts`, `known_hosts2`) and user `--sandbox-ro` paths stay bind-mounted read-only so `ssh` host aliases and SSH agent forwarding work while SSH private keys remain unreadable.
- **WSL.** Only when the host is WSL, bubblewrap inserts extra arguments before the workspace bind. It mounts a tmpfs on `/mnt` and passes `--unsetenv WSL_INTEROP`. If `/mnt/wsl/resolv.conf` exists, that file is bind-mounted read-only so DNS keeps working when `/etc/resolv.conf` points there. If `/run/WSL` is a directory, it is covered with a tmpfs. The `/mnt` tmpfs hides the Windows drives, and clearing `WSL_INTEROP` plus covering `/run/WSL` blocks Windows interop, so a sandboxed command cannot launch a Windows `.exe`. The workspace bind comes after the `/mnt` tmpfs, so a workspace under `/mnt` (for example `/mnt/c/...`) stays usable. Plain Linux does not add these arguments.
- **macOS (`seatbelt`).** Denies writes outside the workspace, virtual `$HOME` (except its `.ssh`), and temporary dirs, and denies read/write of credential roots (including `~/.ssh`), personal folders (`~/Documents`, `~/Desktop`, `~/Downloads`, unless inside workspace), shell histories, and audit logs. Safe `~/.ssh/config` / `known_hosts` literals and `--sandbox-ro` subpaths stay readable (read-only), keeping SSH private keys blocked.
- **Opt-in home and secret environment (`--sandbox-hide-secrets`, `GEMINI_HANDS_SANDBOX_HIDE_SECRETS=1`).** Off unless you pass the flag or set the variable to `1`. It applies only while the OS sandbox is active (Linux bubblewrap or macOS Seatbelt). On Windows, and whenever the sandbox is off (`--no-sandbox`, `GEMINI_HANDS_NO_SANDBOX=1`, or Seatbelt/bubblewrap unavailable), the flag and the variable are accepted and do nothing. While it is on, `run_command` cannot read the rest of the real home, including files that are not already on the credential denylist such as tokens under `~/.config`. Bubblewrap mounts a tmpfs on the home directory before the workspace bind. On WSL, a home that already lives under `/mnt` is covered by that `/mnt` tmpfs instead of a second mount. Seatbelt denies read and write of the home directory, then allows the workspace again. A project directory inside the home stays readable and writable. If the workspace *is* the home (this is the default) or the workspace contains the home, the home is not covered, because covering it would hide the workspace. The virtual `$HOME`, the git and SSH client files copied into it, the read-only host files `~/.ssh/config`, `known_hosts`, and `known_hosts2`, and every `--sandbox-ro` / `GEMINI_HANDS_SANDBOX_RO` path stay available. SSH private keys stay unreadable. Host toolchain directories under the home (`~/go`, `~/.cargo`, `~/.rustup`) are no longer filled in automatically; pass `--sandbox-ro` if a command still needs one. A `--sandbox-ro` path that is the home, or a parent of the home, wins and that tree is readable again. The same mode drops inherited environment variables whose names look like secrets. Names are compared case-insensitively and split on `_`. A variable is dropped when any segment is or ends with `SECRET`, `SECRETS`, `TOKEN`, `TOKENS`, `PASSWORD`, `PASSWD`, `APIKEY`, `APIKEYS`, `CREDENTIAL`, or `CREDENTIALS` (so `MYSECRET` is dropped and `TOKENIZERS` is not), when a segment is exactly `PASS` or `PWD` (`PWD` and `OLDPWD` themselves are kept), or when two neighboring segments are `API`+`KEY`/`KEYS`, `ACCESS`+`KEY`/`KEYS`, `PRIVATE`+`KEY`/`KEYS`, `ACCESS`/`SESSION`/`AUTH`+`TOKEN`/`TOKENS`, or `CLIENT`+`SECRET`/`SECRETS`. Dropped examples include `OPENAI_API_KEY`, `AWS_SECRET_ACCESS_KEY`, `AWS_ACCESS_KEY_ID`, `AWS_SESSION_TOKEN`, `GITHUB_TOKEN`, and `DATABASE_PASSWORD`. Kept examples include `PATH`, `HOME`, `USER`, `SHELL`, `TERM`, `LANG`, `SSH_AUTH_SOCK`, `GOPATH`, and `TOKENIZERS_PARALLELISM`. Values are not inspected, so a password stored under a neutral name is kept. Variables the sandbox itself sets (`HOME`, `PWD`, `PATH`, Linux `TMPDIR`, and the virtual `XDG_*` directories) are still set.
- **Fallback.** Windows and hosts where Seatbelt (including nested macOS sandboxes) or bubblewrap cannot run report `sandbox: none` and enforce the static `Confirm` guard. `--sandbox-hide-secrets` is accepted there and does not change command behavior. Pass `--sandbox-ro <path>` (repeatable) or set `GEMINI_HANDS_SANDBOX_RO` when a tool needs extra read-only host config access.

While the sandbox is active, local and stdio mode do not ask for `Confirm` before a destructive command. The command is attempted; only the OS restrictions above apply. Remote HTTP mode still waits for **Approve once** on `/web`, then `Confirm: true`, even when the sandbox is on. `--no-sandbox` or `GEMINI_HANDS_NO_SANDBOX=1` forces `sandbox: none`.

If the server process itself only has the system `PATH` (`/usr/bin`, `/bin`, `/usr/sbin`, `/sbin`), which is common for a GUI launcher, commands also inherit directories from the user's login shell. `GEMINI_HANDS_NO_LOGIN_PATH=1` skips that probe.

## Destructive commands

This guard runs when `sandbox` is `none`. `rm -rf` aimed at `/`, `/*`, `~`, `*`, recursive `chmod`/`chown`/`find -delete` on root or home, `mkfs` / `shutdown` / `reboot` / `dd`, and destructive `git` (`reset --hard`, `clean -f`, `push --force`) are refused. In remote mode, the owner must click **Approve once** on `/web` before retrying with `Confirm: true`; in local / stdio mode, retry with `Confirm: true` after chat confirmation. `Confirm` is not a way to leave the sandbox.

`--yolo` (or `GEMINI_HANDS_YOLO=1`) is opt-in and disables client `destructiveHint` prompts as well as local `Confirm` and remote `/web` approval guards while keeping the OS sandbox and workspace path confinement active. MCP ToolAnnotations are advisory hints, so host clients or their cloud safety checks may still ask for one-off confirmation on individual high-impact calls (such as full-file overwrites).

On Windows, `run_command` uses `cmd.exe /C` (or `ComSpec`) with no OS sandbox, so this guard stays in charge. Console output that is not UTF-8 is decoded from the OEM code page.

## Audit log

Tool calls are appended to `~/.gemini-hands/audit.jsonl` (override with `--audit-log` or `GEMINI_HANDS_AUDIT_LOG`; `off` / `none` or `--no-audit-log` disables it). Each line is JSON with `ts`, `session`, `tool`, `args`, `output`, and `isError`. The file is mode `0600`. At 5 MiB it is renamed to `audit.jsonl.1` and a new file starts. Arguments are clipped to 500 characters and output to 1500. The in-memory audit page still keeps the latest 200 calls.

## OAuth

`local` and `stdio` do not require OAuth unless a static Bearer token is set. Remote modes enable dynamic client registration for Gemini’s Google redirect hosts and persist clients/tokens in `oauth.json` (`0600`). The owner password is only for the approve page.

OAuth HTTP routes on a remote server:

- `GET /.well-known/oauth-authorization-server`
- `GET /.well-known/oauth-protected-resource`
- `GET /.well-known/oauth-protected-resource/mcp`
- `POST /register`
- `GET` / `POST /authorize`
- `POST /token`
- `POST /oauth/approve`

Token endpoint client authentication accepts `client_secret_basic`, `client_secret_post`, and `none`. `/mcp` requires a Bearer access token (or a configured static Bearer token). Unauthenticated `/mcp` returns HTTP 401 with `WWW-Authenticate` pointing at the protected-resource metadata.

## CORS

Remote `/mcp` sends `Access-Control-Allow-Origin: *` and allows `GET, POST, DELETE, OPTIONS`. Allowed request headers include `Authorization`, `Content-Type`, `Accept`, `MCP-Protocol-Version`, `Mcp-Session-Id`, and `Last-Event-ID`. Exposed headers are `WWW-Authenticate` and `Mcp-Session-Id`. Local `connect=local` does not enable CORS on `/mcp`, so a random webpage cannot read loopback MCP responses.

OAuth metadata, `/register`, `/authorize`, and `/token` also send CORS headers on remote mode.

## Request logging

Remote HTTP logs one line per request to stdout and to `~/.gemini-hands/requests.log` (mode `0600`, rotates at 5 MiB to `requests.log.1`). Tokens, passwords, and codes are redacted. Disable with `GEMINI_HANDS_REQUEST_LOG=0` (also `false`, `off`, or `no`). Local mode does not wrap the handler with this request log.

## HTTP routes

| Path | Role |
|---|---|
| `/mcp`, `/mcp/` | Streamable MCP |
| `/healthz` | Health JSON |
| `/web`, `/web/` | Audit page (owner password) |
| `/web/login` | Audit login |
| `/web/approve`, `/web/deny` | Destructive-command decision |
| `/web/kill` | Stop a background command |
| `/icon.png`, `/icon.svg`, `/favicon.png`, `/favicon.ico` | Icons |
| `/` | Remote origin probe used by some MCP clients |

See also: [Connect](./connect.md) · [Tools](./tools.md) · [CLI reference](./reference.md)
