# 小红书 MCP 服务 — 客户端接入指南

> 本文档供**客户侧 AI（Claude Code）** 阅读并指导客户完成接入。
> 目标：让客户在小红书网页登录后，将登录态注入服务端，然后在 Claude Code 中通过 MCP 使用服务。

---

## 一、整体流程（3 步）

```
1. 客户用 Chrome 登录小红书 → 导出 cookie
2. 运行 inject_cookie 工具将 cookie 推送到服务端
3. 配置 Claude Code MCP，开始使用
```

---

## 二、前置条件

客户需要：

- **Chrome 浏览器**（已登录小红书）
- **Cookie-Editor 扩展**（[Chrome 商店安装](https://chromewebstore.google.com/detail/cookie-editor/hlkenndednhfkekhgcdicdfddnkalmdm)）

---

## 三、登录操作

### 步骤 1：打开小红书并登录

在 Chrome 中打开 [https://www.xiaohongshu.com](https://www.xiaohongshu.com)，确认已登录（能看到右上角头像）。

### 步骤 2：导出 Cookie

1. 点击 Chrome 工具栏中的 **Cookie-Editor** 图标（饼干图标）
2. 点击右下角 **Export** 按钮
3. 弹窗中会显示 JSON 格式的 cookie 数据，按 `Ctrl+A`（Mac: `Cmd+A`）全选，`Ctrl+C` 复制

### 步骤 3：推送到服务端

将复制的 JSON 通过以下接口推送到服务端（服务商会提供具体地址）：

```bash
curl -X POST https://<服务商域名>/acc1/api/v1/login/cookies \
  -H "Content-Type: application/json" \
  -d '{"cookies": <步骤2复制的JSON数组>}'
```

**示例**（假设服务商给的是 `https://mcp.example.com/acc1`）：

```bash
curl -X POST https://mcp.example.com/acc1/api/v1/login/cookies \
  -H "Content-Type: application/json" \
  -d '{"cookies": [{"name":"web_session","value":"abc123...","domain":".xiaohongshu.com",...}]}'
```

### 步骤 4：验证登录

```bash
curl https://<服务商域名>/acc1/api/v1/login/status
```

返回 `"is_logged_in": true` 即表示登录成功。

---

## 四、配置 Claude Code MCP

在 Claude Code 项目根目录创建或编辑 `.mcp.json`：

```json
{
  "mcpServers": {
    "小红书-账号1": {
      "type": "http",
      "url": "https://<服务商域名>/acc1/mcp",
      "headers": {
        "Authorization": "Bearer <服务商提供的Token>"
      }
    },
    "小红书-账号2": {
      "type": "http",
      "url": "https://<服务商域名>/acc2/mcp",
      "headers": {
        "Authorization": "Bearer <服务商提供的Token>"
      }
    }
  }
}
```

**各字段说明：**

| 字段 | 说明 |
|------|------|
| `"小红书-账号1"` | MCP server 名称，可自由命名（建议用有意义的名称如"美妆号""母婴号"） |
| `url` | 服务商提供的 MCP 端点地址 |
| `Authorization` | 服务商提供的访问 Token，用于鉴权 |

配置完成后重启 Claude Code，即可在对话中调用小红书相关工具。

---

## 五、可用功能

配置完成后，Claude Code 可直接调用以下能力：

| 功能 | 说明 |
|------|------|
| 发布图文笔记 | 标题 + 正文 + 图片 URL |
| 发布视频笔记 | 标题 + 正文 + 本地视频文件 |
| 搜索内容 | 关键词搜索，支持按类型/时间/排序筛选 |
| 获取笔记详情 | 查看笔记内容、评论、互动数据 |
| 查看用户主页 | 获取指定用户的信息和笔记列表 |
| 查看我的主页 | 获取当前登录用户的信息 |
| 发表/回复评论 | 对笔记发表评论或回复他人 |
| 点赞/收藏 | 点赞或收藏指定笔记 |
| 查看首页推荐 | 获取首页信息流 |

---

## 六、常见问题

### Cookie 多久过期？
小红书 cookie 有效期不固定，通常几天到几周。如果发现操作失败，重新执行「步骤 1-3」更新 cookie 即可。

### 为什么不用扫码登录？
小红书真实扫码登录可能触发验证码等交互式验证，不适合自动化。使用 cookie 注入更稳定可靠。

### 支持几个账号？
取决于你购买的服务套餐。每个账号对应一个独立的 MCP server 端点（`/acc1`、`/acc2`...），分别注入各自的 cookie。
