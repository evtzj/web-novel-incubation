# Go 后端逐文件说明

## 启动和依赖

### `backend/go.mod`

声明 Go 模块名、Go 版本和直接依赖。目前使用 Gin 提供 HTTP 路由，GORM 操作数据库，并配置 SQLite/PostgreSQL 驱动。

### `backend/go.sum`

记录依赖包的内容校验值，由 Go 自动维护，用于确保不同电脑安装到相同依赖内容，不应手工修改。

### `backend/.env.example`

列出后端支持的环境变量，包括监听地址、数据库驱动、数据库连接地址、CORS 来源和是否写入演示数据。真实密码不能写进这个文件。

### `backend/cmd/api/main.go`

程序入口，只负责组装组件：读取配置、连接数据库、建表、写入演示数据、创建 Repository/Service/Handler、启动 HTTP 服务。业务逻辑不放在入口文件。

## 通用基础设施

### `backend/internal/config/config.go`

集中读取和解析环境变量。其他模块通过 `Config` 获取配置，不需要到处调用 `os.Getenv`。

### `backend/internal/database/database.go`

根据配置连接 SQLite 或 PostgreSQL，设置 GORM 日志级别，并运行当前 MVP 的自动建表。

### `backend/internal/database/seed.go`

创建本地演示作品、网文章节、漫画分话和页面。只有数据库为空且 `SEED_DEMO=true` 时执行，不属于正式内容管理功能。

### `backend/internal/domain/models.go`

定义核心领域与数据库模型：

- `Work`：网文和漫画共享的作品资料。
- `Chapter`：网文文字章节。
- `ComicEpisode`：漫画分话。
- `ComicPage`：某一分话中的图片及排序。
- `ContentType`：`novel` 或 `comic`。
- `PublishStatus`：`draft` 或 `published`。

## HTTP 层

### `backend/internal/http/router.go`

创建 Gin Router，注册健康检查、作品路由和管理路由，同时提供崩溃恢复、请求日志、CORS、基础安全响应头和统一 404 JSON。

### `backend/internal/http/router_test.go`

使用内存 SQLite 和 `httptest` 做 HTTP 集成测试，验证作品列表、类型筛选、网文目录、正文、漫画目录、漫画页和统一错误结构。测试不依赖正在运行的服务器。

## 作品业务模块

### `backend/internal/work/contracts.go`

定义 API 输入和输出结构，例如创建作品、更新作品、创建章节、创建漫画分话及目录项。它是 HTTP JSON 与内部模型之间的边界。

### `backend/internal/work/handler.go`

HTTP 控制器：读取 URL、查询参数和 JSON，请求交给 Service，最后转换成 HTTP 状态码与 JSON。这里不直接写 SQL。

### `backend/internal/work/service.go`

业务规则层，负责校验作品类型和状态、防止内容类型错配、计算网文字数、生成发布时间、组装目录，并将数据库冲突转换为业务错误。

### `backend/internal/work/repository.go`

数据访问层，集中保存 GORM 查询。负责作品、章节、漫画分话的查询和写入，避免 Handler 与 Service 到处拼 SQL。

## 前端关键文件

### `frontend/src/api.ts`

前端访问后端的唯一入口。所有页面复用这里的请求函数，避免接口路径散落在 Vue 组件中。

### `frontend/src/types.ts`

与 Go API JSON 对应的 TypeScript 类型。后端字段变化时，需要同步更新这里。

### `frontend/vite.config.ts`

把前端开发时的 `/api` 代理到 Go 后端 `127.0.0.1:8080`。

### `frontend/src/views/`

页面组件目录，分别包含首页、作品详情、网文阅读器和漫画阅读器。

### `frontend/src/styles.css`

整个平台的响应式视觉样式。参考图中的排行榜、卡片、作品详情和阅读形态属于这一层，不影响 Go 后端结构。
