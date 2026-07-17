# Docker 使用说明

## 0. 重点注意

写在最前面。

- 启动后，会产生一个 `images/` 目录，用于存储发布的图片。它会挂载到 Docker 容器里面。
  如果要使用本地图片发布的话，请确保图片拷贝到 `./images/` 目录下，并且让 MCP 在发布的时候，指定文件夹为：`/app/images`，否则一定失败。

## 1. 获取 Docker 镜像

### 1.1 从 Docker Hub 拉取（推荐）

我们提供了预构建的 Docker 镜像，可以直接从 Docker Hub 拉取使用：

```bash
# 拉取最新镜像
docker pull xpzouying/xiaohongshu-mcp
```

Docker Hub 地址：[https://hub.docker.com/r/xpzouying/xiaohongshu-mcp](https://hub.docker.com/r/xpzouying/xiaohongshu-mcp)

### 1.2 从阿里云镜像源拉取（国内用户推荐）

国内用户可以使用阿里云容器镜像服务，拉取速度更快：

```bash
# 拉取最新镜像
docker pull crpi-hocnvtkomt7w9v8t.cn-beijing.personal.cr.aliyuncs.com/xpzouying/xiaohongshu-mcp
```

### 1.3 自己构建镜像（可选）

在有项目的Dockerfile的目录运行

```bash
docker build -t xpzouying/xiaohongshu-mcp .
```

`xpzouying/xiaohongshu-mcp`为镜像名称和版本。

<img width="2576" height="874" alt="image" src="https://github.com/user-attachments/assets/fe7e87f1-623f-409f-8b54-e11d380fc7b8" />

## 2. 手动 Docker Compose

> **国内用户提示**：如需使用阿里云镜像源，请修改 `docker-compose.yml` 文件，注释掉 Docker Hub 镜像行，取消阿里云镜像行的注释：
> ```yaml
> # image: xpzouying/xiaohongshu-mcp
> image: crpi-hocnvtkomt7w9v8t.cn-beijing.personal.cr.aliyuncs.com/xpzouying/xiaohongshu-mcp
> ```

```bash
# 注意：在 docker-compose.yml 文件的同一个目录，或者手动指定 docker-compose.yml。

# --- 启动 docker 容器 ---
# 启动 docker-compose
docker compose up -d

# 查看日志
docker logs -f xpzouying/xiaohongshu-mcp

# 或者
docker compose logs -f
```

查看日志，下面表示成功启动。

<img width="1012" height="98" alt="image" src="https://github.com/user-attachments/assets/c374f112-a5b5-4cf6-bd9f-080252079b10" />


```bash
# 停止 docker-compose
docker compose stop

# 查看实时日志
docker logs -f xpzouying/xiaohongshu-mcp

# 进入容器
docker exec -it xiaohongshu-mcp bash

# 手动更新容器
docker compose pull && docker compose up -d
```

## 3. 使用 MCP-Inspector 进行连接

**注意 IP 换成你自己的 IP**

<img width="2606" height="1164" alt="image" src="https://github.com/user-attachments/assets/495916ad-0643-491d-ae3c-14cbf431c16f" />

对应的 Docker 日志一切正常。

<img width="1662" height="458" alt="image" src="https://github.com/user-attachments/assets/309c2dab-51c4-4502-a41b-cdd4a3dd57ac" />

## 4. 配置代理（可选）

如果需要通过代理访问小红书，可以通过 `XHS_PROXY` 环境变量配置。

### 使用 docker run

```bash
docker run -e XHS_PROXY=http://user:pass@proxy:port xpzouying/xiaohongshu-mcp
```

### 使用 docker-compose

在 `docker-compose.yml` 的 `environment` 中添加 `XHS_PROXY`：

```yaml
environment:
  - ROD_BROWSER_BIN=/usr/bin/google-chrome
  - COOKIES_PATH=/app/data/cookies.json
  - XHS_PROXY=http://user:pass@proxy:port
```

支持 HTTP/HTTPS/SOCKS5 代理。日志中会自动隐藏代理的认证信息，输出示例：

```
Using proxy: http://***:***@proxy:port
```

## 5. Docker 启动方式

`docker-compose.pilot.yml` 已配置 5 个相互隔离的账号容器：

| 账号 | 容器名 | MCP 地址 | 数据目录 |
| --- | --- | --- | --- |
| 账号 1 | `xhs-acc1` | `http://localhost:18060/mcp` | `./acc1/data` |
| 账号 2 | `xhs-acc2` | `http://localhost:18061/mcp` | `./acc2/data` |
| 账号 3 | `xhs-acc3` | `http://localhost:18062/mcp` | `./acc3/data` |
| 账号 4 | `xhs-acc4` | `http://localhost:18063/mcp` | `./acc4/data` |
| 账号 5 | `xhs-acc5` | `http://localhost:18064/mcp` | `./acc5/data` |

首次启动或代码改动后，在项目的 `docker` 目录执行：

```bash
docker compose -f docker-compose.pilot.yml up -d --build
```

镜像已经构建完成时，日常启动不需要重新构建：

```bash
docker compose -f docker-compose.pilot.yml up -d
```

查看容器状态和日志：

```bash
docker compose -f docker-compose.pilot.yml ps
docker compose -f docker-compose.pilot.yml logs -f
```

停止 5 个账号容器：

```bash
docker compose -f docker-compose.pilot.yml down
```

每个容器独立保存 Cookie 和发布图片，不能让多个账号共用同一个 `data` 目录。

## 6. inject_cookie 用法

登录不再通过 MCP 获取二维码。请在项目根目录运行 `inject_cookie` 登录工具；工具会打开可见的浏览器，等待你完成网页登录，然后自动提取 Cookie 并注入指定账号容器。

macOS 或 Linux 先编译工具：

```bash
go build -o inject_cookie ./cmd/inject_cookie
```

通过 `-server` 指定要登录的账号。例如账号 2 对应端口 `18061`：

```bash
./inject_cookie -server http://localhost:18061
```

5 个账号的完整命令如下：

```bash
./inject_cookie -server http://localhost:18060
./inject_cookie -server http://localhost:18061
./inject_cookie -server http://localhost:18062
./inject_cookie -server http://localhost:18063
./inject_cookie -server http://localhost:18064
```

每次浏览器打开后，登录对应的小红书账号，再回到终端按 Enter。工具会自动验证该容器的登录状态。

不想生成二进制时，也可以直接通过源码运行：

```bash
go run ./cmd/inject_cookie -server http://localhost:18061
```

### Windows 使用方式

`inject_cookie` 支持 Windows，无需修改登录逻辑。Windows x64 用户可在 PowerShell 中编译并运行：

```powershell
go build -o inject_cookie.exe ./cmd/inject_cookie
.\inject_cookie.exe -server http://localhost:18061
```

也可以在 macOS 或 Linux 上交叉编译 Windows x64 版本，再把 `inject_cookie.exe` 复制到 Windows：

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o inject_cookie.exe ./cmd/inject_cookie
```
