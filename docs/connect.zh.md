# 接到 Gemini Hands

<p>
  <a href="./connect.md">English</a> · <a href="./connect.zh.md">简体中文</a> · <a href="../README.zh.md">README</a>
</p>

Gemini Hands 始终在本机监听。网页版 Gemini 经 HTTPS 进来。本机客户端可用 `stdio` 或 `http://127.0.0.1:7676/mcp`。

<p align="center"><img src="./architecture.svg" alt="网页版 Gemini 经 HTTPS 连到这台电脑。Gemini Hands 在本机监听，并操作文件和命令。"></p>

<p align="center"><img src="./modes.svg" alt="local、tailscale、cloudflare、public 四种接法"></p>

默认端口 `7676`。`public` 听 `0.0.0.0`；其余接法默认听 `127.0.0.1`，除非设置了 `listenHost`。

不必自己买域名。Tailscale Funnel 和 Cloudflare 临时隧道都能给 Gemini 一个 HTTPS 主机名。

## 四种接法

| 接法 | `connect` | 网页版 Gemini | 谁开隧道 |
|---|---|---|---|
| 只给本机 | `local` | 连不过来 | 无。填 `http://127.0.0.1:7676/mcp` 或用 stdio |
| Tailscale Funnel | `tailscale` | `https://机器名.ts.net/mcp` | 启动时 `tailscale funnel --bg --yes <端口>` |
| Cloudflare 隧道 | `cloudflare` | `https://xxxx.trycloudflare.com/mcp` 或自定义域名 | 启动时 `cloudflared`（临时或命名隧道） |
| 已有公网 HTTPS | `public` | 你填的 `https://域名/mcp` | 你的反代把 443 转过来 |

### local

只给这台电脑上的客户端。不启用 OAuth。适合本机 Gemini、调试、`stdio`。

### tailscale

1. 安装并登录 Tailscale（[下载](https://tailscale.com/download)），确认托盘或菜单栏图标处于已连接状态。
2. 在 [Tailscale 管理后台 DNS](https://login.tailscale.com/admin/dns) 打开 **MagicDNS** 和 **HTTPS Certificates**。
3. **首次开通 Funnel 的网页授权。** DNS 页面没有单独的 Funnel 开关。账号/节点第一次调用 `tailscale funnel` 时，会打印一次性授权链接（`https://login.tailscale.com/f/funnel?node=...`），并一直等到你在浏览器打开并点击 **Enable**。
   - 如果启动停在「正在开通 Tailscale Funnel…」，打开打印出的链接，或手动执行：

     ```bash
     tailscale funnel --bg --yes 7676
     ```

     ```powershell
     & "C:\Program Files\Tailscale\tailscale.exe" funnel --bg --yes 7676
     ```

4. 执行 `gemini-hands init --connect tailscale` 后 `gemini-hands serve`。公网地址留空，启动时自动开通 Funnel。未检测到 `tailscale` 时会打印安装说明并退出。
5. 主机名一般是 `https://<机器名>.<tailnet>.ts.net`，重启也不会变。

常见装法：macOS 官网 App 或 `brew install --cask tailscale`；Windows 安装包或 `winget install Tailscale.Tailscale`；Linux 发行版包或 `curl -fsSL https://tailscale.com/install.sh | sh`。

### cloudflare

`cloudflared` 依次查找 `GEMINI_HANDS_CLOUDFLARED`、构建时可选内嵌二进制（`make build-bundled`）、`~/.gemini-hands/bin/cloudflared`、`PATH`，均未命中时在 `serve` 时自动下载并校验 SHA256。把 `cloudflared` 装进 `PATH` 最省事。临时隧道不需要 Cloudflare 账号，也不需要自购域名。

- **临时隧道（`*.trycloudflare.com`）**：

  ```bash
  gemini-hands init --connect cloudflare
  gemini-hands serve
  ```

  启动后会打印公网域名与 `/mcp` 地址。网页版 Gemini 必须使用**这次启动打印的**主机名。

- **固定域名 + Cloudflare Tunnel Token**：

  1. 在 Cloudflare Zero Trust（**Networks → Tunnels**）建好隧道，**Public Hostname** 指向 `http://127.0.0.1:7676`。
  2. 写入 Token（保存在 `0600` 权限的 `~/.gemini-hands/cloudflare.json`）并启动：

     ```bash
     gemini-hands init --connect cloudflare --cf-token <CF_TUNNEL_TOKEN>
     gemini-hands config set cf-token=<CF_TUNNEL_TOKEN> cf-protocol=http2 bearer-token=auto
     gemini-hands serve
     ```

- **受限网络与其他 MCP 客户端**：`serve` 支持 `--protocol auto|http2|quic`（`GEMINI_HANDS_TUNNEL_PROTOCOL`）、`--proxy <url>`（`GEMINI_HANDS_TUNNEL_PROXY` / `HTTPS_PROXY` / `HTTP_PROXY` / `ALL_PROXY`）、`--cf-token`（`CLOUDFLARE_TUNNEL_TOKEN`）与 `--bearer-token <token|auto>`（`GEMINI_HANDS_BEARER_TOKEN`）。静态 Bearer 与 OAuth 2.1 可同时用于 `/mcp`。`init` 与 `config set` 对应 `cf-protocol`、`cf-proxy`、`cf-token`、`bearer-token`。`gemini-hands config set cf-token=` 可清除 Token，退回临时隧道。
- **外部手动隧道**：若你在外部自行运行 `cloudflared`，不设 `--cf-token`，并把 `https://space.你的域名` 写入 `publicBaseUrl`，`serve` 不会再拉起一份 `cloudflared`。

Named Tunnel 把 HTTPS 转到 `http://127.0.0.1:7676` 时，`Host` 仍是公网主机名。服务听在回环地址上，MCP SDK 对非回环 Host 返回 HTTP 403，除非该主机名已写入配置。写入公网根地址后，只放行这个主机名和 443 端口。

若要保持 SDK 原检查：在 Cloudflare Zero Trust 编辑已发布路由，打开 Additional application settings → HTTP Settings，把 **HTTP Host Header** 设为 `127.0.0.1:7676`。

常见 `cloudflared` 装法：`brew install cloudflared`；`winget install Cloudflare.cloudflared` 或 `.msi`；Debian/Ubuntu apt 或 GitHub Releases 的 `.deb`；其他 Linux 把对应二进制放进 `PATH`。

### public

前面已有 Nginx / Caddy / 云负载均衡终止 TLS。Gemini Hands 听 `0.0.0.0:<端口>`。配置里填浏览器已经能打开的 https 根地址，不要带 `/mcp`。

```bash
gemini-hands init --connect public --public-url https://space.example.com --port 7676
gemini-hands serve
```

## 接到网页版 Gemini

```mermaid
sequenceDiagram
    participant You as 你
    participant Hands as Gemini Hands
    participant Gemini as 网页版 Gemini
    You->>Hands: serve（Funnel 或 Cloudflare）
    Hands-->>You: https://主机/mcp + 主人密码
    You->>Gemini: 自定义 Connector 地址，ID/Secret 留空
    Gemini->>Hands: OAuth 注册并授权
    You->>Hands: 粘贴主人密码
    Hands-->>Gemini: code 和令牌
    Gemini->>Hands: 调用 MCP 工具
```

1. 服务必须在跑。
2. 打开 [gemini.google.com/customize/connectors](https://gemini.google.com/customize/connectors) → **+ Custom**。
3. MCP Server URL 填 `gemini-hands url` 的输出。必须以 `https://` 开头、以 `/mcp` 结尾，例如：

   ```text
   https://macbook-air.你的tailnet.ts.net/mcp
   https://xxxx.trycloudflare.com/mcp
   ```

4. **Client ID**、**Client Secret** 留空。动态客户端注册会接受 Gemini 的 `oauth-redirect*.googleusercontent.com` 回调。
5. 批准页粘贴主人密码：启动日志里那一行，或 `gemini-hands password`。它在 `~/.gemini-hands/auth.json` 的 `ownerToken`，不是 Google 账号密码。
6. 连上之后，普通对话和 Gemini Task 都可以调工具。在对话里选中这个已连接的应用。

Google 按**主机名**绑定 Connector。同一主机名下再挂第二个测试 Connector 可能 401。并行测试请换主机名（例如 `*.ts.net` 和 `*.trycloudflare.com`）。

trycloudflare 每次启动主机名都会变，Gemini 里要改成新地址。Tailscale Funnel 或 Cloudflare Named Tunnel 可以长期使用固定地址。

## 本机 stdio

```bash
gemini-hands stdio
```

协议走 stdout，人看的日志在 stderr。若已有配置，会沿用 `workspace` 和 `holdMs`。stderr 还会打印工作目录、沙箱模式、审计日志路径，以及一段可直接复制的 `mcpServers` JSON。

## 审计页和图标

远程接法启动后：

- 审计页：`https://主机名/web/`（先用主人密码登录；展示待批准的破坏性命令、可停止的运行中后台命令、`manage_plan` 计划与结论、`session_memory` 摘要，以及最近 200 条工具调用）
- 图标：`https://主机名/icon.png`（还有 `/icon.svg`、`/favicon.png`、`/favicon.ico`）

MCP `initialize` 会带上 `title` 和 `icons`。网页版 Gemini 自定义应用目前多半仍显示默认图标；文件已经按协议挂上。

健康检查：`GET /healthz`。

## 排错

| 现象 | 处理 |
|---|---|
| Gemini 要填 Client ID / Secret | 动态注册失败。看服务日志或 `~/.gemini-hands/requests.log` 里的 `POST /register`，确认服务在跑、隧道通、回调主机名被允许 |
| 授权页不知道填什么 | `gemini-hands password`，或启动日志 `Owner password:` /「主人密码:」 |
| 授权后 401 | 同一主机名下挂了第二个 Connector，或 trycloudflare 主机名已经变了 |
| 批准后 POST /token 返回 400 | 检查 OAuth 客户端凭据是否与已注册客户端一致（HTTP Basic 与表单字段均支持） |
| 命名隧道下 POST /mcp 返回 403 | 源站在回环地址，`Host` 却是公网主机名。把该根地址写入配置，或把隧道的 HTTP Host Header 设为 `127.0.0.1:<端口>` |
| 已连接但没有工具 | 在网页版 Gemini 的对话里显式选中这个已连接的应用 |
| `url` 只有 `http://127.0.0.1` | 远程接法还没启动，或还在申请隧道 |
| 一直卡在「正在开通 Tailscale Funnel…」 | 确认 Tailscale 已登录；打开 MagicDNS 与 HTTPS 证书；手动跑 `tailscale funnel --bg --yes 7676`，打开授权链接并点 **Enable** |
| Tailscale Funnel 失败 | 已安装并登录？Funnel / HTTPS 证书打开了？在 PATH 里？看 `~/.gemini-hands/tailscale.log` |
| 未找到 `tailscale` | Tailscale 模式需要安装 `tailscale`，装好后再 `serve` |
| trycloudflare 超时 | 看 `~/.gemini-hands/cloudflared.log`；网络要能连 Cloudflare |
| 改了配置但行为没变 | `gemini-hands stop && gemini-hands serve` |
| 端口被占 | 看启动日志换到的端口；或 `stop` 后再启动 |

```bash
gemini-hands doctor
curl -sS http://127.0.0.1:7676/healthz
curl -sS "$(gemini-hands url | sed 's|/mcp$||')/healthz"
```

另见：[工具](./tools.zh.md) · [安全](./security.zh.md) · [命令行参考](./reference.zh.md)
