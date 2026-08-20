# Web Novel Incubation API

香港本地纯网文 H5 平台的 MVP 后端。当前实现作品与章节的录入、发布和公开读取链路。

## 本地启动

要求 Python 3.9+。

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements-dev.txt
cp .env.example .env
alembic upgrade head
uvicorn app.main:app --reload
```

API 文档：<http://127.0.0.1:8000/docs>

本地默认使用 SQLite。部署到 PostgreSQL 时设置：

```dotenv
DATABASE_URL=postgresql+psycopg://user:password@localhost:5432/novel_platform
```

## 核心公开接口

- `GET /api/books`
- `GET /api/books/{book_id}`
- `GET /api/books/{book_id}/chapters`
- `GET /api/chapters/{chapter_id}`

## MVP 内容录入接口

- `POST /api/admin/books`
- `PUT /api/admin/books/{book_id}`
- `POST /api/admin/books/{book_id}/chapters`
- `PUT /api/admin/chapters/{chapter_id}`

管理员鉴权尚未实现，这些写接口只能用于本地开发和受保护的测试环境，不能直接暴露到公网。

## 测试

```bash
pytest
```

