## 模板化方案 A（最轻量）

目标：保持现有结构不做额外脚手架，每次新项目只需手工改 `.env` 和前端标题。

### 1. 用模板创建新仓库
- 在 GitHub 将本仓库标记为 Template。
- 新项目点击 “Use this template” 创建新仓库（不会带历史）。

### 2. 初始化本地
- 克隆新仓库并进入目录。
- 复制 `.env.example` 为 `.env`，至少修改：
  - `JWT_SECRET`：换成新随机值。
  - 如需改 DB 账号/库名，保持 `POSTGRES_*` 与 `DB_*` 一致。
- 可选：如果想本地调试 Go/Vue，运行一次依赖安装：
  - 后端：`cd server && go mod download`
  - 前端：`cd web && npm install`

### 3. 启动验证
- 一键启动：`make up`（或 `docker compose up --build`）。
- 流程：Postgres → migrate 自动跑 → backend → frontend (Nginx 3000)。
- 验证登录链路（示例，可替换用户名）：
  - 注册：`curl -X POST http://localhost:3000/api/users -H "Content-Type: application/json" -d '{"username":"demo","password":"demo","email":"demo@example.com"}'`
  - 登录取 token：`curl -X POST http://localhost:3000/api/login -H "Content-Type: application/json" -d '{"username":"demo","password":"demo"}'`
  - 带 token 访问用户列表：`curl http://localhost:3000/api/users -H "Authorization: Bearer <token>"`

### 4. 手工定制（方案 A 的核心）
- 改项目名称/前端标题：编辑 `web/src/App.vue` 的标题或首页文案；如需改浏览器 tab title，可改 `web/index.html` 中的 `<title>`。
- 其他配置：按需调整 `.env` 的 DB/端口/模式；需要更严格 TLS 时把 `DB_SSLMODE` 改为 `require/verify-full` 并配置证书。

### 5. 日常命令速查
- `make up` / `make up-d`：前台/后台启动。
- `make down`：停止并清理容器。
- `make logs` / `make ps`：查看日志/状态。
- `make migrate` / `make migrate-down`：手动跑迁移 up / 回滚一步。
- 无 make 时，可用等价的 `docker compose ...` 命令。
