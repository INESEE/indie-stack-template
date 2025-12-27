## Indie Web Dev Quickstart

1) 环境准备  
- 安装 Docker / Docker Compose。  
- 复制 `.env.example` 为 `.env`，可直接用默认本地值：`DB_HOST=postgres`、`DB_PORT=5432`、`DB_SSLMODE=disable`、`DB_MAX_CONNS=10`、`JWT_SECRET=dev-secret-change-me`、`GIN_MODE=release` 等，如需改密码/库名保持前后端一致。

2) 启动（会自动迁移）  
- 执行：`docker compose up --build`。  
- 流程：Postgres 就绪 → `migrate` 容器自动跑 `migrations` → 后端启动 → 前端 Nginx 监听 3000。迁移失败会让启动报错，请查看 migrate 容器日志。

3) 验证  
- 注册：`curl -X POST http://localhost:3000/api/users -H "Content-Type: application/json" -d '{"username":"demo","password":"demo","email":"demo@example.com"}'`  
- 登录：`curl -X POST http://localhost:3000/api/login -H "Content-Type: application/json" -d '{"username":"demo","password":"demo"}'` 拿到 `access_token`。  
- 带 token 访问用户列表：`curl http://localhost:3000/api/users -H "Authorization: Bearer <access_token>"`。  
- 健康检查：`curl http://localhost:3000/api/db-check`。

4) 常见调整  
- 若数据库远程/开启 TLS，将 `.env` 的 `DB_SSLMODE` 改为 `require`/`verify-full` 并配证书。  
- 如果想在开发模式看到 Gin 调试日志，将 `GIN_MODE` 改为 `debug`。  
- 修改依赖后记得在 `server/` 运行 `go mod tidy`，再 `docker compose up --build`。

## 模板使用指南
- GitHub 上将本仓库标记为 Template，之后新项目直接 “Use this template” 创建空历史的新仓库，避免 fork 绑定。
- 新项目第一步：复制 `.env.example` 为 `.env`，必要时修改项目名/端口/密钥，然后 `make up` 或 `docker compose up --build` 跑通基础链路（自动迁移 + 登录）。
- 如需个性化：修改前端标题/logo、调整路由、添加新迁移；保持 `/api` 走 Nginx 反代，JWT 逻辑单一。

## Makefile 快捷命令
- `make up` / `make up-d`：构建并前台/后台启动。
- `make down`：停止并清理容器。
- `make logs`：跟随所有服务日志；`make ps`：查看状态。
- `make migrate` / `make migrate-down`：手动跑迁移 up / 回滚一步（依赖 migrate 服务）。
- `make tidy`：在 `server/` 运行 `go mod tidy`。

如果没有 `make`，可用等价命令：`docker compose up --build`、`docker compose down`、`docker compose run --rm migrate up` 等。

## 模板化方案 A（最轻量）
- 保持现有结构，不增加额外脚手架。
- 新项目操作：用 GitHub “Use this template” 创建仓库 → 复制 `.env.example` 为 `.env` 并改 `JWT_SECRET`/DB 配置 → 如需改前端标题，编辑 `web/src/App.vue`/`web/index.html` 的文案 → `make up` 一键启动。
- 详细步骤与示例命令见 `TEMPLATE_USAGE.md`。
