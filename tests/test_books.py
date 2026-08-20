from fastapi.testclient import TestClient


def create_published_book(client: TestClient) -> dict:
    response = client.post(
        "/api/admin/books",
        json={
            "title": "维港夜行",
            "description": "发生在香港的都市故事。",
            "author_name": "测试作者",
            "category": "都市",
            "status": "published",
        },
    )
    assert response.status_code == 201
    return response.json()


def test_published_book_reading_flow(client: TestClient) -> None:
    book = create_published_book(client)
    chapter_response = client.post(
        f"/api/admin/books/{book['id']}/chapters",
        json={
            "title": "第一章 夜班渡轮",
            "sort_order": 1,
            "content": "渡轮驶离码头，维港的灯在水面摇晃。",
            "status": "published",
        },
    )
    assert chapter_response.status_code == 201
    chapter = chapter_response.json()

    books_response = client.get("/api/books")
    assert books_response.status_code == 200
    assert books_response.json()[0]["title"] == "维港夜行"

    detail_response = client.get(f"/api/books/{book['id']}")
    assert detail_response.status_code == 200

    chapters_response = client.get(f"/api/books/{book['id']}/chapters")
    assert chapters_response.status_code == 200
    assert chapters_response.json()[0]["id"] == chapter["id"]
    assert "content" not in chapters_response.json()[0]

    reading_response = client.get(f"/api/chapters/{chapter['id']}")
    assert reading_response.status_code == 200
    assert reading_response.json()["content"].startswith("渡轮")


def test_drafts_are_not_public(client: TestClient) -> None:
    response = client.post(
        "/api/admin/books",
        json={"title": "草稿作品", "author_name": "作者", "status": "draft"},
    )
    assert response.status_code == 201
    book_id = response.json()["id"]

    assert client.get("/api/books").json() == []
    assert client.get(f"/api/books/{book_id}").status_code == 404


def test_duplicate_chapter_order_returns_conflict(client: TestClient) -> None:
    book = create_published_book(client)
    payload = {"title": "第一章", "sort_order": 1, "content": "正文"}

    assert client.post(f"/api/admin/books/{book['id']}/chapters", json=payload).status_code == 201
    response = client.post(f"/api/admin/books/{book['id']}/chapters", json=payload)

    assert response.status_code == 409

