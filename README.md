# ✈️ 简旅 1zTrip

<div align="center">

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Flutter](https://img.shields.io/badge/Flutter-3.41+-02569B?logo=flutter&logoColor=white)](https://flutter.dev)
[![Gin](https://img.shields.io/badge/Gin-008ECF?logoColor=white)](https://gin-gonic.com)
[![Eino](https://img.shields.io/badge/Eino-Agent-FF6B6B?logoColor=white)](https://github.com/cloudwego/eino)

**AI 驱动的智能旅行规划助手** —— 让每一次出行都轻松从容

</div>

---

### 📖 项目简介

**简旅（1zTrip）** 是一款基于 AI Agent 技术的智能旅行规划应用。只需描述你的出行需求，AI 就能为你推荐目的地、规划行程、查询天气，让旅行规划变得简单高效。

### ✨ 核心功能

- 🗺️ **智能目的地推荐** — 基于 AI 对话推荐旅行目的地
- 🌤️ **实时天气查询** — 获取目的地当前天气
- 📅 **天气预报** — 查看未来多天天气趋势
- 💬 **多轮对话记忆** — 支持上下文连续对话
- 🖼️ **图片理解** — 支持上传图片进行智能分析

### 🚀 快速开始

#### 环境依赖

| 依赖    | 版本要求 | 下载地址                                                                     |
| ------- | -------- | ---------------------------------------------------------------------------- |
| Go      | 1.25.5+  | [go.dev/dl](https://go.dev/dl)                                               |
| Node.js | 24（12306 MCP） | [nodejs.org](https://nodejs.org/) |
| Flutter | 3.41+    | [docs.flutter.dev/get-started](https://docs.flutter.dev/get-started/install) |

#### 第一步：克隆项目

```bash
git clone git@github.com:aimmetal-tech/1ztrip.git
cd 1ztrip
```

仓库根目录还没有 `.env` 时，运行 `cp .env.example .env` 创建它。在 `.env` 中配置 `POSTGRES_DSN`、`JWT_SECRET` 和 `MODEL_CONFIG_ENCRYPTION_KEY`。

##### 配置模型加密密钥

`MODEL_CONFIG_ENCRYPTION_KEY` 用于加密保存的用户模型 API Key。如果数据库已有加密的模型 API Key，从原 `.env` 或备份恢复原密钥。数据库里还没有这类记录时，可以生成新密钥，并在后续启动时沿用。请随数据库备份一同保管密钥。

Windows 用户可以在 PowerShell 运行下面的命令。它会生成 32 字节随机密钥，将包含 64 个十六进制字符的完整配置行复制到剪贴板。把这行粘贴到 `.env`，替换空的 `MODEL_CONFIG_ENCRYPTION_KEY=`。

```powershell
$keyBytes = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
try { $rng.GetBytes($keyBytes) } finally { $rng.Dispose() }
$keyHex = [BitConverter]::ToString($keyBytes).Replace('-', '').ToLowerInvariant()
Set-Clipboard -Value "MODEL_CONFIG_ENCRYPTION_KEY=$keyHex"
```

有 OpenSSL 的环境也可以运行 `openssl rand -hex 32`，将输出填到 `.env` 的 `MODEL_CONFIG_ENCRYPTION_KEY=` 后面。注册登录后，进入 Web 或 Android 的设置填写模型名称、Base URL 和 API Key。

首次上线、GitHub Actions 发布和站主授权见 [服务器部署](docs/deployment.md)。

#### 第二步：启动后端服务

```bash
cd server

# 安装依赖
go mod tidy
npm ci --prefix mcp/12306

# 启动服务，端口由 .env 中的 SERVER_PORT 指定
go run .
```

默认 API 地址为 `http://localhost:18080`。

换机器时，在 `server/` 重新运行 `npm ci --prefix mcp/12306`。Go 启动后会直接通过 Node.js 运行项目内已安装的查票工具。Docker 部署在仓库根目录构建 `docker build -f server/Dockerfile -t 1ztrip .`，构建时会安装相同版本的依赖，运行时仍按现有部署配置提供 `.env` 和可连接的 PostgreSQL。

从 `server/` 执行上述 npm 命令时，依赖安装到 `mcp/12306/node_modules/`，下载缓存写入 `.npm-cache/`。可用 `npm.cmd --prefix mcp/12306 config get cache` 检查实际缓存路径。如果终端已设置 `npm_config_cache`，可以用 `npm.cmd ci --prefix mcp/12306 --cache .npm-cache` 在本次安装中显式指定项目缓存。

Windows 下可以在 `server/` 使用 PowerShell 进行一次真实余票查询验证：

```powershell
$env:RAIL_MCP_INTEGRATION = "1"
go test -count=1 -v ./internal/agent/tools -run '^Test12306MCPTicketSearchIntegration$'
Remove-Item Env:RAIL_MCP_INTEGRATION
```

#### 启用可选的远程 MCP

在项目根目录的 `.env` 中填写你要启用的服务。飞常准填 `VARIFLIGHT_API_KEY`，高德 MCP 填 `AMAP_MAPS_API_KEY`。两者的默认地址是各自的官方 MCP。高德 REST 地点接口另读 `AMAP_API_KEY`。

RollingGo 酒店和景点门票共用 ROLLINGGO_KEY。航班报价仅使用飞常准 VARIFLIGHT_API_KEY。RollingGo Flight 已停用，保留的地址和密钥不会触发连接。

填好后用 PowerShell 在 `server/` 检查每个已配置服务能否返回 MCP 工具清单：

```powershell
$env:EXTERNAL_MCP_INTEGRATION = "1"
go test -count=1 -v ./internal/agent/tools -run '^TestExternalMCPToolsIntegration$'
Remove-Item Env:EXTERNAL_MCP_INTEGRATION
```

#### 第三步：启动 Flutter 客户端

```bash
cd app

# 安装依赖
flutter pub get

# 启动调试模式
flutter run
```

#### 在浏览器里体验

只预览网页时，在 `server/` 下运行 `go run ./cmd/web`，打开终端打印的地址。预览只监听本机，读取根目录 `.env` 中的 `WEB_PORT`，默认地址为 `http://127.0.0.1:8781/`。也可以直接打开 [web/index.html](web/index.html) 浏览离线示例。

在 `server/` 下运行 `go run .` 时，Web 和 API 共用 `SERVER_PORT`。使用示例配置时，打开 `http://localhost:18080/web/`，页面会自动填入当前后端地址。

从后端的 `/web/` 打开时，浏览器通过有效期内的 Cookie 保持登录。部署时使用同一 HTTPS 域名，并让反向代理保留请求的 Host。独立预览可以填写后端地址并用 Bearer Token 联调，刷新页面后需重新登录。自定义 `CLIENT_USER_AGENT_TOKEN` 时需与 Web 客户端标记 `1zTrip Web` 匹配。

Web 支持流式对话、停止、发送「继续」恢复、历史会话、行程和铁路车票任务，以及站内消息。对话模型和 Jev 选项按当前账号和浏览器保存，可用选项由服务端配置决定。

地图支持免 Key 底图、定位和四点选区。选区按起点、终点、两侧边界的顺序标记，仅筛选换乘站。在线地点查询和换乘站坐标核验可以使用本地 `.env` 的 `AMAP_API_KEY`，或在 Web 个人中心为当前浏览会话填写自己的 Key。服务端部署允许浏览器单独提供 Key 时，可以将服务器的高德 Key 留空。

在地图的「查票方式」中，可查直达、比较换乘或规划多城旅行。选起点、终点和出发日期后查询。换乘可以指定必经城市和两个边界城市。多城旅行可加 1–3 个旅游城市，每段单独选出发日期。保存后从首页打开行程，继续规划游玩和住宿。

首页、对话、城市内规划和路线规划共享个人行程。路线规划从 12306 和航班 MCP 获取实时报价，支持直达、换乘、分段选择与返程时间限制。助手创建和修改行程均需用户核对，每位用户在滚动两分钟内最多确认五次有效写入。接口见 [行程工作区](docs/chat-api.md#web-itinerary-workspaces)。

Web 静态资源和 API 路由测试可在 `server/` 下运行 `go test ./internal/api -run '^TestWeb' -v`。

### 🤝 贡献指南

1. Fork 本仓库
2. 创建功能分支：`git checkout -b feature/your-feature`
3. 提交变更：`git commit -m "feat: add new feature"`
4. 推送分支：`git push origin feature/your-feature`
5. 提交 Pull Request

### 📄 许可证

本项目基于 [Apache License 2.0](LICENSE) 开源协议。
