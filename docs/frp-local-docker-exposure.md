# 本地 Docker 服务通过 FRP 对外提供访问

## 一、目标

在本地电脑运行 5 个小红书 MCP Docker 容器，通过公网服务器上的 `frps` 将它们提供给其他人使用。

端口规划：

| 账号 | 本地 MCP 地址 | 公网 MCP 地址 |
| --- | --- | --- |
| 账号 1 | `http://127.0.0.1:18060/mcp` | `http://139.196.230.142:6000/mcp` |
| 账号 2 | `http://127.0.0.1:18061/mcp` | `http://139.196.230.142:6001/mcp` |
| 账号 3 | `http://127.0.0.1:18062/mcp` | `http://139.196.230.142:6002/mcp` |
| 账号 4 | `http://127.0.0.1:18063/mcp` | `http://139.196.230.142:6003/mcp` |
| 账号 5 | `http://127.0.0.1:18064/mcp` | `http://139.196.230.142:6004/mcp` |

> 公网端口只是当前规划。执行配置前，需要确认服务器的 `6000` 至 `6004` 没有被占用，并已在云服务器安全组和系统防火墙中放行。

## 二、重要安全说明

当前项目的 `/mcp` 和 `/api/v1` 接口没有访问鉴权。FRP 的 `auth.token` 只用于验证 `frpc` 能否连接 `frps`，不能限制公网用户调用 MCP 接口。

因此不建议把 `6000` 至 `6004` 直接永久开放给所有公网 IP。正式给其他人使用前，至少选择一种保护方式：

1. 在云服务器安全组中只允许指定客户 IP 访问。
2. 在 FRP 前增加带 HTTPS 和访问鉴权的 Nginx 或 Caddy 网关。
3. 给本项目增加 Bearer Token 鉴权后再开放。

用户提供过的 FRP token 已出现在聊天内容中，正式配置时建议在 `frps` 和 `frpc` 两端更换为新的高强度随机 token。

## 三、配置文件放置位置

不要把包含真实 token 的 `frpc.toml` 放进 Git 仓库。

macOS 或 Linux 推荐位置：

```text
~/.config/frp/frpc.toml
```

Windows 推荐位置：

```text
C:\Users\<用户名>\AppData\Local\frp\frpc.toml
```

macOS 或 Linux 创建目录后，应限制文件权限：

```bash
mkdir -p ~/.config/frp
chmod 700 ~/.config/frp
chmod 600 ~/.config/frp/frpc.toml
```

## 四、本地启动 Docker

进入项目的 `docker` 目录：

```bash
cd /Users/zhangjingzheng/Desktop/ai/xiaohongshu-mcp/docker
```

首次启动或代码改动后执行：

```bash
docker compose -f docker-compose.pilot.yml up -d --build
```

镜像已经构建完成时，日常启动执行：

```bash
docker compose -f docker-compose.pilot.yml up -d
```

检查 5 个容器：

```bash
docker compose -f docker-compose.pilot.yml ps
```

验证本地端口：

```bash
curl http://127.0.0.1:18060/health
curl http://127.0.0.1:18061/health
curl http://127.0.0.1:18062/health
curl http://127.0.0.1:18063/health
curl http://127.0.0.1:18064/health
```

只有 5 个地址都能正常响应后，才继续配置 FRP。

## 五、frpc 配置

将下面内容写入本地的 `frpc.toml`。`<新的 FRP TOKEN>` 必须替换为与服务器 `frps.toml` 完全一致的真实 token。

```toml
serverAddr = "139.196.230.142"
serverPort = 7000
auth.method = "token"
auth.token = "<新的 FRP TOKEN>"

[[proxies]]
name = "xhs-account-1"
type = "tcp"
localIP = "127.0.0.1"
localPort = 18060
remotePort = 6000

[[proxies]]
name = "xhs-account-2"
type = "tcp"
localIP = "127.0.0.1"
localPort = 18061
remotePort = 6001

[[proxies]]
name = "xhs-account-3"
type = "tcp"
localIP = "127.0.0.1"
localPort = 18062
remotePort = 6002

[[proxies]]
name = "xhs-account-4"
type = "tcp"
localIP = "127.0.0.1"
localPort = 18063
remotePort = 6003

[[proxies]]
name = "xhs-account-5"
type = "tcp"
localIP = "127.0.0.1"
localPort = 18064
remotePort = 6004
```

原始配置中的 `localPort = 7070` 不适用于当前 Docker 配置，因为 5 个容器实际监听的是本机 `18060` 至 `18064`。另外，TOML 字符串必须使用英文半角双引号 `"`，不能使用中文弯引号 `“”`。

## 六、服务器端检查

公网服务器必须已经运行 `frps`，并满足以下条件：

1. `frps` 监听 `7000`，供本地 `frpc` 建立控制连接。
2. `frps.toml` 中的 token 与本地 `frpc.toml` 一致。
3. 阿里云安全组放行 TCP `7000`，建议只允许本地公网出口 IP访问。
4. 阿里云安全组放行对外服务端口 TCP `6000` 至 `6004`，建议只允许客户 IP 访问。
5. 服务器系统防火墙同步放行所需端口。
6. 如果 `frps` 配置了 `allowPorts`，需要包含 `6000` 至 `6004`。

修改服务器配置后应重启 `frps`，并确认没有端口冲突。后续 AI 在执行此步骤前，必须先读取服务器当前的 `frps.toml` 和运行状态，不能直接覆盖现有配置。

## 七、本地启动 frpc

确保本地 `frpc` 与服务器 `frps` 使用兼容版本，然后在前台启动，方便第一次排错：

```bash
frpc -c ~/.config/frp/frpc.toml
```

日志中 5 个代理都显示启动成功后，再配置为后台常驻。macOS 推荐使用 `launchd`，Linux 推荐使用 `systemd`，Windows 推荐使用任务计划程序或 Windows Service。

本地电脑休眠、关机、退出 Docker 或退出 `frpc` 后，公网服务都会中断。用于长期服务时，需要关闭自动休眠，并让 Docker 和 `frpc` 开机自动启动。

## 八、公网验证

从另一台不在本地局域网内的机器执行：

```bash
curl http://139.196.230.142:6000/health
curl http://139.196.230.142:6001/health
curl http://139.196.230.142:6002/health
curl http://139.196.230.142:6003/health
curl http://139.196.230.142:6004/health
```

全部成功后，客户可以按账号使用对应的 MCP 地址，例如：

```text
http://139.196.230.142:6001/mcp
```

登录 Cookie 仍在本地 Docker 容器中管理。例如给账号 2 更换登录账号：

```bash
./inject_cookie -server http://localhost:18061
```

不要通过公网地址执行 Cookie 注入。

## 九、停止与排错

停止 FRP 时先结束本地 `frpc`。停止 Docker：

```bash
cd /Users/zhangjingzheng/Desktop/ai/xiaohongshu-mcp/docker
docker compose -f docker-compose.pilot.yml down
```

排错顺序：

1. 检查本地 Docker 容器是否运行。
2. 检查 `127.0.0.1:18060` 至 `18064` 是否可访问。
3. 检查 `frpc` 日志是否全部显示代理启动成功。
4. 检查服务器 `frps` 日志。
5. 检查服务器端口占用、阿里云安全组和系统防火墙。
6. 最后再从外部网络检查 `6000` 至 `6004`。

## 十、交给后续 AI 的执行要求

后续 AI 应按以下顺序执行，并在每一步返回验证结果：

1. 检查本地 Docker、`frpc` 以及服务器 `frps` 的当前状态和版本。
2. 检查服务器现有配置和端口占用，不覆盖已有代理。
3. 生成新的随机 FRP token，并分别安全写入服务端和本地配置；禁止提交到 Git。
4. 启动并验证 5 个 Docker 容器的本地健康检查。
5. 配置 `frps`、安全组和防火墙，只开放必要来源和端口。
6. 写入本地 `frpc.toml`，设置权限后启动 `frpc`。
7. 从外部网络验证 5 个公网健康检查和 MCP 连接。
8. 配置本地 `frpc` 开机启动前，先征得用户同意。
9. 未经用户同意，不推送代码，不向公网暴露 Cookie 注入接口，不扩大安全组访问范围。
