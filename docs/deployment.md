# 1zTrip 服务器部署

应用镜像内含 Go API、Web 页面及 12306 MCP。PostgreSQL 和 Redis 由 Docker Compose 启动，应用镜像由 GitHub Actions 发布到阿里云 ACR 个人版。

## 首次初始化

Ubuntu 需要 Docker Compose v2、`curl`、`openssl` 和 `flock`。给 SSH 部署用户准备可写的 `/opt/1ztrip` 和可用的 Docker 权限。把仓库中的 `tripctl`、`compose.dependencies.yaml`、`.env.example` 上传到该目录。用部署账号执行以下命令。

```sh
cd /opt/1ztrip
sh tripctl init
sh tripctl status
```

脚本为新部署建立 `1ztrip-net`、独立 PostgreSQL 数据卷和 Redis，并等待受管依赖通过健康检查。首次初始化时生成缺少的凭据。已经按旧流程配置 `1ztrip-postgres` 的服务器应保留现有 `.env`、数据库密码和数据卷，`init` 会使用已填写的连接配置。托管 PostgreSQL 或 Redis 也可以预先在 `.env` 中配置。保留 `.env` 和 `.trip/dependencies.env` 的私密备份。恢复数据库时需要一并恢复 `MODEL_CONFIG_ENCRYPTION_KEY`。

在仓库的 Actions Secrets 设置 `SERVER_HOST`、`SERVER_SSH_KEY`、`SERVER_KNOWN_HOSTS`。SSH 默认用户为 `deploy`、端口为 `22`，如有变化设置 `SERVER_USER`、`SERVER_PORT`。从服务器可信终端读取 Host Key 的公钥并生成已知主机记录。

```sh
awk '{print "1ztrip-deploy " $1 " " $2}' /etc/ssh/ssh_host_ed25519_key.pub
```

## 配置 ACR 和发布

在 GitHub 仓库的 **Settings → Secrets and variables → Actions** 配置仓库变量 `ACR_IMAGE` 和 Secrets `ACR_USERNAME`、`ACR_PASSWORD`。变量填写完整的 ACR 个人版公网镜像地址，例如 `crpi-xxxx.cn-hangzhou.personal.cr.aliyuncs.com/scqwq/1ztrip`。地址只含域名、命名空间和仓库名。Secrets 使用阿里云 ACR「访问凭证」中的登录名和固定密码。

在服务器用部署用户执行 `docker login --username scqwq crpi-xxxx.cn-hangzhou.personal.cr.aliyuncs.com`，用同一个公网仓库的访问凭证登录。Actions 和服务器分别用各自的 Docker 登录状态推送和拉取镜像。

从 GHCR 迁移时，先以部署用户运行 `sh tripctl auto-off`，上传新版 `tripctl` 至临时文件 `tripctl.acr.new`。在 `/opt/1ztrip` 用 `sh -n tripctl.acr.new` 校验后备份旧脚本并替换。当前容器可以继续服务，历史 GHCR 发布记录仍可用于回滚。

服务器脚本和 ACR 凭据准备好后，推送包含新版 Workflow 的新 `v*.*.*` 标签。Actions 会构建和推送镜像，再将版本登记到服务器。初始化后的自动更新默认开启。如果自动更新关闭，用 `sh tripctl auto-status` 确认待发布镜像是 ACR 的目标版本，再运行 `sh tripctl update`。服务器通过健康检查后记录当前版本。

## 日常管理

从 `/opt/1ztrip` 用部署用户执行命令。

| 命令 | 行为 |
| --- | --- |
| `sh tripctl start` | 启动应用。若停站时已下载新的待发布版本，则启动该版本。 |
| `sh tripctl stop` | 停止应用并记录停站状态，保留 PostgreSQL 和 Redis。 |
| `sh tripctl status` | 查看应用、自动更新与待发布镜像状态。 |
| `sh tripctl auto-on` | 开启自动更新，并立即处理最新收到的待发布版本。 |
| `sh tripctl auto-off` | 暂停服务器自动应用新版本。Actions 继续构建镜像并传递发布通知。 |
| `sh tripctl auto-status` | 查看自动更新开关与是否有待发布版本。 |
| `sh tripctl update` | 手动处理最新收到的待发布版本，自动更新关闭时也可执行。 |

停站期间收到新版本时，应用保持停止。处理更新会下载镜像，待手动开站再应用。正在运行时，新版本启动失败会尝试恢复上次通过健康检查的版本。如果 SSH 通知本身失败，在 GitHub Actions 重跑失败的部署任务，让服务器收到该版本。

```sh
curl -fsS http://127.0.0.1:18081/health
docker logs --tail 100 1ztrip-server
```

Web 生产入口使用公网 HTTPS 18080。反向代理保留原始 Host（含端口）并允许流式响应，将请求转到宿主机 18081。应用容器内继续监听 18080，`tripctl` 统一以宿主机 18081 启动当前、待发布和回滚版本。18081 供内部转发，公网 80 供证书验证。注册账号后，在 Web 或 Android 配置支持流式和工具调用的 OpenAI 兼容模型。模型地址支持公共 HTTPS 端点，API Key 按账号加密保存。部署方的 MCP 密钥在服务器 `.env` 中配置。

## 授予站主

先准备一个已有账号，再由服务器上的部署账号授予站主。全新实例可以通过 SSH 隧道暂时启用普通注册，创建首个账号后关闭开关。将以下示例用户名换成实际用户名，输入 `yes` 确认。

```sh
docker exec -it 1ztrip-server /app/server owner grant alice
docker exec -it 1ztrip-server /app/server owner transfer bob
```

首次用 `grant`，变更站主用 `transfer`。站主登录 Web 后，从账号菜单进入「站点管理」查看账号、封禁或恢复和查看使用统计。封禁会使该账号已有的登录令牌失效，恢复后用户需要重新登录。模型调用统计从安装此功能开始计数，包含同一轮对话内的多次上游调用。

## 控制注册

`/opt/1ztrip/.env` 中的 `PUBLIC_REGISTRATION_ENABLED` 默认为 `false`。要开放普通注册，填写 `true`，保存后用 `sh tripctl stop` 和 `sh tripctl start` 重启应用。关闭开关使用同样的步骤。已有账号可以继续登录。

站主在 Web 的「站点管理」中生成并复制邀请码。新生成的码在 6 小时内可用，成功注册一个账号后失效。Web 和 Android 都从「邀请码注册」提交邀请码与确认密码。普通注册也要求确认密码。
