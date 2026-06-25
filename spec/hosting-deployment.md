# 小红书 MCP 托管服务部署方案 (Spec / TODO)

> 目标：把本项目作为**付费托管服务**提供给单个客户使用。客户在自己机器上用 Claude，
> 通过 MCP 调用我托管的 10 个小红书账号能力。**不交付源码、可按到期断供、能防白嫖。**

---

## 0. 核心结论（已确认的设计决策）

- **运行位置**：10 个 docker 容器跑在**我家里电脑**（住宅 IP，对小红书风控友好）。
- **公网入口**：家里无公网 IP，用一台**国内 VPS 做跳板**，frp 反向隧道把家里端口暴露出去。
- **访问控制**：用 **Token 鉴权**（不是 license）。软件不在客户那跑，无需 license；只需在 VPS 闸门挡住非客户。
- **收费抓手**：到期 = 我这边 `docker stop`（guard 脚本自动化）。续费改日期重启。客户全程无感。
- **不侵入**：MCP 项目代码**一行不改**。鉴权/限流全在外层（Caddy）实现。
- **单客户结论**：不需要 license 服务、不需要授权程序。一个固定 Token + 一个到期脚本即可。
- **登录方式**：改为外部注入 cookie（`POST /api/v1/login/cookies`），不再提供二维码接口。
- **镜像构建**：本地源码构建（`Dockerfile.arm64`，Debian Bookworm + apt 安装 Chromium）。

```
客户机器 Claude ─HTTPS+Token─> VPS(公网)                 家里电脑(NAT后)
                              ┌──────────────┐           ┌─────────────────────┐
                              │ Caddy        │           │ frpc(主动外连VPS)   │
                              │ Token鉴权+TLS │           │   ⇅ 隧道             │
                              │ /acc1../acc10 │◀══隧道════│ 10个xhs容器          │
                              │ frps         │           │ :18060..:18069       │
                              └──────────────┘           │ 各自cookie卷         │
                                                         └─────────────────────┘
```

---

## 1. 待决策项（开工前需确认）

- [x] **出口 IP**：**全走家里 IP**（不配代理）。⚠️ 10 号挤一个家庭 IP 有矩阵风控风险，
      先跑通后观察存活率，必要时再给高价值号补代理。
- [x] **入口方案**：先用 **VPS-IP:端口 + 自签证书** 起步（免备案）；将来要正规再换备案域名+443。
- [x] **灰度起步**：**先起 2 个容器**跑通全链路，验证 OK 再扩到 10 个。
- [x] **登录方式**：外部注入 cookie 而非扫码（真机有验证码需交互，不可靠）。
- [ ] **VPS 规格**：是否已有国内 VPS？（小带宽小内存即可，只做转发）
- [ ] **家里电脑**：内存是否够 10 个 Chrome 峰值（建议 ≥16G）？是否能 7×24 常开？

---

## 2. 实施清单（分阶段，逐步完善）

### Phase 1 — 家里：把容器跑起来 ✅ 基础
- [x] 编写 `docker-compose.pilot.yml`（2 账号试跑，本地构建 ARM 镜像）
- [x] `docker compose up -d --build` 构建并启动
- [x] 本机自测：`curl http://localhost:1806X/health` 全部 healthy ✅
- [x] Chromium 启动正常 ✅
- [ ] **注入真实 cookie 验证登录链路**（客户用浏览器扩展导出 → 我 POST 注入）
- [ ] 验证成功后扩到 10 账号 compose

### Phase 2 — 打通内网穿透（frp 隧道）
- [ ] VPS 安装 frps，写 `frps.toml`（bindPort + 强 token，建议开 TLS）
- [ ] 家里安装 frpc，写 `frpc.toml`（把 18060~18069 映射到 VPS 本地同名端口）
- [ ] VPS 防火墙：**只放行 443 与 frp 控制端口**；18060~18069 仅 localhost 可达（不对公网）
- [ ] 验证：VPS 上 `curl http://127.0.0.1:1806X/health` 能通到家里容器

### Phase 3 — VPS 闸门：Token 鉴权 + HTTPS + 路由
- [ ] 安装 Caddy，写 `Caddyfile`：
  - [ ] 校验 `Authorization: Bearer <固定Token>`，否则 401
  - [ ] `/acc1/*..../acc10/*` 分流到 `127.0.0.1:18060..18069`（`handle_path` 剥前缀）
  - [ ] 自签证书（IP 模式下）
- [ ] 生成 Token：`openssl rand -hex 32`
- [ ] 验证：带对 Token 能调通，错/缺 Token 返回 401

### Phase 4 — 客户接入
- [ ] 编写客户用 `claude_mcp_config.json`（MCP server 命名用有意义的名称如"美妆号/母婴号"）
- [ ] 在客户机器上安装/配置 Claude Code，写入上面的 MCP 配置
- [ ] 客户侧验证：在 Claude 里指定某账号执行一次只读操作（如 `list_feeds`）跑通

### Phase 5 — 收费自动化（到期断供）
- [ ] 编写 `license-guard.sh`：读 `expiry.txt`，未到期保证 `up -d`，到期 `stop`
- [ ] 配 cron 每小时执行一次 guard 脚本
- [ ] 容器加 `restart: unless-stopped`，确保断电恢复后按到期状态正确开/关
- [ ] 演练：把 `expiry.txt` 改成昨天 → 确认自动停；改回未来 → 确认自动恢复

### Phase 6 — 稳定性与运维（长期）
- [ ] 家里电脑：frpc + docker 设开机自启；建议配 UPS
- [ ] 监控：容器健康、frp 隧道状态、磁盘（cookie/日志）告警
- [ ] 日志与对账：记录调用量（用于纠纷/将来计费）
- [ ] 风控观察：跟踪账号存活率，必要时增配代理 / 降频

---

## 3. 实际调试记录与坑点（2026-06-25）

### 坑 1：代理 TUN 模式导致容器没网
- **现象**：容器内 `curl` 任何外网都失败，DNS 返回 `198.18.1.x`（fake-ip）
- **根因**：宿主机跑了 **Clash Verge Rev（PID 458）+ Surge（PID 2985）**（TUN 模式），
  全系统 DNS 被劫持为 fake-ip。Docker 容器出站到不了 TUN 的 fake-ip，导致彻底没网
- **检测方法**：`nslookup www.baidu.com` 返回私有地址（198.18.x）→ 代理还在；
  `netstat -rn | grep 198.18` 有记录
- **临时修法**：彻底退出代理软件（不只是关开关，要退出进程让 TUN 虚拟网卡卸载）
- **根治**：给 Docker 网段加代理直连规则；或 compose 里配 `HTTPS_PROXY` 走代理

### 坑 2：ARM64 没有 Google Chrome
- **现象**：`fork/exec /usr/bin/google-chrome: no such file or directory`
- **根因**：compose 里写了 `ROD_BROWSER_BIN=/usr/bin/google-chrome`，但 Google 不提供 Linux arm64 Chrome
- **解决**：删掉 compose 里的 `ROD_BROWSER_BIN`，用 apt 安装 Chromium 并在 Dockerfile 里设路径

### 坑 3：go-rod ARM64 自动下载 URL 拼接 bug
- **现象**：`Not able to find a valid URL to download [...]//1321438/ [...]`
- **根因**：go-rod 拼出的 ARM64 下载 URL 里平台号缺失（`//` 中间为空字符串），三个下载源全挂
- **结论**：不要依赖 go-rod 自动下载，在镜像里预装浏览器

### 坑 4：Debian Bookworm 源换阿里云格式问题
- **现象**：`sed -i 's|http://deb.debian.org|https://mirrors.aliyun.com|g'` 后 apt 报找不到包
- **根因**：Debian Bookworm 源文件（`.sources`）格式是 `URIs: http://deb.debian.org/debian`，
  简单替换 host 会拼出错误 URL（变成 `URIs: https://mirrors.aliyun.com/debian` 而非 `URIs: https://mirrors.aliyun.com/debian-security` 等）
- **修法**：直接用 Debian 官方源（比 ubuntu archive 稳），不换源；但国内慢

### 坑 5：`| tail -20` 管道卡死 docker compose 构建
- **现象**：构建在后台跑完但不退出，`tail` 输出为空，进程僵死
- **根因**：`docker compose up -d --build 2>&1 | tail -20` 中，compose 输出管道满后阻塞，
  tail 等 compose 退出才开始读，互锁死
- **解决**：不加管道，`docker compose up -d --build 2>&1` 直接跑

### 坑 6：cookie 注入的安全边界
- HttpOnly cookie（`web_session` 等）无法通过 `document.cookie` 获取
- 浏览器扩展（Cookie-Editor）是导出 HttpOnly cookie **最稳的方式**
- CDP 脚本（`--remote-debugging-port`）自己调试可以用，给客户用**不可靠**（Chrome 重启、端口冲突、平台差异等一堆坑）

### 当前状态快照
- **分支**：`feat/login-by-cookie`（含 5 个 commit，未推送远程）
- **容器**：2 个（`xhs-acc1:18060`，`xhs-acc2:18061`），ARM 本地源码构建，Chromium 正常启动
- **镜像**：`xhs-mcp:local`，约 326MB
- **待办**：注入真实 cookie 验证登录 → frp 穿透 → VPS Caddy 鉴权

---

## 4. 已知风险与注意事项

- [ ] **风控**：账号共用一个家庭 IP 可能被判矩阵 → 高价值号配独立住宅代理
- [ ] **视频/本地图片**：`publish_with_video` 只收本地文件路径，文件须在家里容器卷内；
      客户没法直接放文件 → 图文优先用图片 URL；视频需设计上传通道（待定）
- [ ] **隐私边界**：我的服务器持有客户小红书账号 cookie，需在协议中写明
- [ ] **家用上行带宽**：发图发视频走家里上行，大量发布会慢
- [ ] **备案**：国内域名 + 443 需 ICP 备案；未备案先用 IP+端口+自签起步
- [ ] **平台合规**：小红书自动化可能违反其用户协议，商业化对外提供有平台风险，需知悉
- [ ] **开源协议**：商用前确认本项目 LICENSE（MIT/Apache 宽松；GPL 类有义务）

---

## 5. 交付物清单（最终产出）

| 文件 | 位置 | 说明 |
|------|------|------|
| `docker-compose.pilot.yml` / `.multi.yml` | 家里 | 容器编排（pilot 试跑，multi 全量）|
| `.env`（可选） | 家里 | `PROXY_1..10` 代理 |
| `frpc.toml` | 家里 | 隧道客户端 |
| `frps.toml` | VPS | 隧道服务端 |
| `Caddyfile` | VPS | Token 鉴权 + HTTPS + 路由 |
| `license-guard.sh` + cron | 家里 | 到期自动停/恢复 |
| `expiry.txt` | 家里 | 客户到期日 |
| `claude_mcp_config.json` | 客户 | MCP server 配置 |
| `部署说明.md` | — | 串联以上的操作手册 |

---

## 6. 不做的事（明确排除，避免过度设计）

- ❌ 不做传统 license（在线激活/验签/防破解）—— 运行权在我手里，无意义
- ❌ 不做多客户网关（APISIX/Kong）—— 单客户用不上，将来再说
- ❌ 不改 MCP 项目源码 —— 鉴权全在外层
- ❌ 不做按调用计费 —— 当前按"账号数 + 到期"包月即可
- ❌ 不给客户写 CDP 导 cookie 脚本 —— 浏览器扩展更稳
