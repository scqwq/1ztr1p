Server端项目结构

```
  server/
  ├── cmd/                   # 应用入口
  │   └── server/
  │       └── main.go        # 主程序入口
  ├── internal/              # 内部业务逻辑(不对外暴露)
  │   ├── api/               # HTTP handlers 和路由
  │   │   ├── handler/       # 各资源的 handler
  │   │   ├── middleware/    # Gin middleware
  │   │   └── router.go      # 路由配置
  │   ├── service/           # 业务逻辑层
  │   ├── repository/        # 数据访问层
  │   ├── model/             # 数据模型和 DTO
  │   ├── agent/             # Eino ADK Agent 定义
  │   │   ├── agent/         # Agent 实现
  │   │   ├── prompt/        # Prompt 模板
  │   │   └── tool/          # Agent 工具定义
  │   └── config/            # 配置管理
  ├── pkg/                   # 可复用的公共包
  │   ├── database/          # 数据库连接
  │   ├── logger/            # 日志
  │   └── utils/             # 工具函数
  ├── docs/
  │   └── api/               # API 文档(可选 Swagger)
  ├── deployments/           # 部署配置
  ├── scripts/               # 构建和部署脚本
  ├── go.mod
  └── README.md
```
