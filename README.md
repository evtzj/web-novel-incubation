# 海港故事 · 网文与漫画 H5 平台

移动端优先的香港本地网文与漫画平台 MVP。前端使用 Vue 3 + TypeScript，后端使用 Go + Gin + GORM，开发环境默认 SQLite，正式部署支持 PostgreSQL。

## 项目结构

```text
.
├── backend/    # Go API、数据模型、业务逻辑和测试
├── frontend/   # Vue H5、作品详情及两套阅读器
└── docs/       # API 契约和逐文件说明
```

## 启动 Go 后端

```bash
cd backend
go mod download
go run ./cmd/api
```

默认地址：<http://127.0.0.1:8080>。首次启动自动创建 SQLite 表和演示数据。

切换 PostgreSQL：

```bash
export DATABASE_DRIVER=postgres
export DATABASE_URL='postgres://user:password@127.0.0.1:5432/harbour_stories?sslmode=disable'
export SEED_DEMO=false
go run ./cmd/api
```

## 启动 Vue 前端

另开终端：

```bash
cd frontend
npm install
npm run dev
```

访问 <http://127.0.0.1:5173>。Vite 会把 `/api` 请求代理到 Go 的 `127.0.0.1:8080`。

## 验证

```bash
cd backend
go test ./...
go vet ./...

cd ../frontend
npm run build
```

## 当前边界

- 已支持作品发现、详情、目录、网文正文和漫画分页。
- 写接口尚未接入管理员鉴权，不能直接暴露到公网。
- GORM `AutoMigrate` 仅适合当前 MVP；正式产生生产数据前应引入版本化数据库迁移。
- 漫画演示图在前端本地；正式图片应上传对象存储并经 CDN 分发。

详细说明：

- [后端逐文件说明](docs/BACKEND_STRUCTURE.md)
- [前后端 API 契约](docs/API_CONTRACT.md)
