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
| Flutter | 3.41+    | [docs.flutter.dev/get-started](https://docs.flutter.dev/get-started/install) |

#### 第一步：克隆项目

```bash
git clone git@github.com:aimmetal-tech/1ztrip.git
cd 1ztrip

# 配置环境变量
cp .env.example .env
```

#### 第二步：启动后端服务

```bash
cd server

# 安装依赖
go mod tidy

# 启动服务，端口由 .env 中的 SERVER_PORT 指定
go run .
```

使用示例配置时，API 地址为 `http://localhost:18080`。

#### 第三步：启动 Flutter 客户端

```bash
cd app

# 安装依赖
flutter pub get

# 启动调试模式
flutter run
```

#### 在浏览器里体验

在仓库根目录运行 `python scripts/serve_web.py`（Python 3.8+），打开终端打印的地址。Web 预览只监听本机，默认地址为 `http://127.0.0.1:8781/`。也可以直接打开 [web/index.html](web/index.html) 浏览离线示例。

在根目录的 `.env` 中分别设置 `WEB_PORT=8781` 和 `SERVER_PORT=18080`。两个服务同时运行时请选择不同的可用端口。改动哪个端口，就重启对应服务；当前终端设置的同名环境变量优先于文件配置。

使用 AI 对话时，先启动 Go 后端，在页面右上角选择「连接后端」，填写服务实际监听的地址和简旅账号，也可以注册新账号。登录后支持连续提问；刷新页面后需重新登录。Android 完整客户端位于 [app/lib](app/lib)。

### 🤝 贡献指南

1. Fork 本仓库
2. 创建功能分支：`git checkout -b feature/your-feature`
3. 提交变更：`git commit -m "feat: add new feature"`
4. 推送分支：`git push origin feature/your-feature`
5. 提交 Pull Request

### 📄 许可证

本项目基于 [Apache License 2.0](LICENSE) 开源协议。
