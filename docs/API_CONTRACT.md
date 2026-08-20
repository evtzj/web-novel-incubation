# 前后端 API 契约 V0.1

基础前缀：`/api`

JSON 字段统一使用 `snake_case`。时间统一返回 RFC 3339 字符串。`content_type` 只允许 `novel` 或 `comic`，`status` 只允许 `draft` 或 `published`。

## 公开读取

```http
GET /api/health
GET /api/works?content_type=novel&offset=0&limit=20
GET /api/rankings?content_type=comic&limit=10
GET /api/works/{work_id}
GET /api/works/{work_id}/catalog
GET /api/chapters/{chapter_id}
GET /api/comic-episodes/{episode_id}
```

作品示例：

```json
{
  "id": 1,
  "title": "维港拾光者",
  "cover_url": null,
  "description": "一封来自二十年前的信……",
  "author_name": "南风写字",
  "category": "都市悬疑",
  "content_type": "novel",
  "status": "published",
  "view_count": 28640,
  "favorite_count": 3821,
  "created_at": "2026-08-20T16:00:00+08:00",
  "updated_at": "2026-08-20T16:00:00+08:00"
}
```

目录接口根据作品类型返回网文章节或漫画分话，但统一使用：

```json
{
  "id": 1,
  "title": "第一章 没有署名的信",
  "sort_order": 1,
  "published_at": "2026-08-20T16:00:00+08:00",
  "content_type": "novel"
}
```

## 内容录入

```http
POST /api/admin/works
PUT  /api/admin/works/{work_id}
POST /api/admin/works/{work_id}/chapters
PUT  /api/admin/chapters/{chapter_id}
POST /api/admin/works/{work_id}/comic-episodes
```

这些接口尚未实现管理员鉴权，上线前必须保护。

## 统一错误

```json
{
  "code": "NOT_FOUND",
  "message": "resource not found"
}
```

前端应根据稳定的 `code` 判断错误类型，不应解析 `message` 文案。

## 兼容接口

迁移期间暂时保留 `/api/books`、`/api/books/{id}` 和 `/api/books/{id}/chapters`。新前端只使用 `/api/works`，兼容接口确认无人调用后再删除。
