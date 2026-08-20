from __future__ import annotations

from datetime import datetime, timezone
from typing import Any

from fastapi import APIRouter, Depends, HTTPException, Query, status
from sqlalchemy import select
from sqlalchemy.exc import IntegrityError
from sqlalchemy.orm import Session

from app.database import get_db
from app.models import Book, Chapter, PublishStatus
from app.schemas import (
    BookCreate,
    BookRead,
    BookUpdate,
    ChapterCreate,
    ChapterRead,
    ChapterSummary,
    ChapterUpdate,
)

router = APIRouter(prefix="/api")


def get_or_404(db: Session, model: Any, object_id: int):
    item = db.get(model, object_id)
    if item is None:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Resource not found")
    return item


def chapter_word_count(content: str) -> int:
    return len("".join(content.split()))


@router.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok"}


@router.get("/books", response_model=list[BookRead])
def list_books(
    db: Session = Depends(get_db),
    offset: int = Query(default=0, ge=0),
    limit: int = Query(default=20, ge=1, le=100),
) -> list[Book]:
    statement = (
        select(Book)
        .where(Book.status == PublishStatus.published)
        .order_by(Book.updated_at.desc())
        .offset(offset)
        .limit(limit)
    )
    return list(db.scalars(statement))


@router.get("/books/{book_id}", response_model=BookRead)
def get_book(book_id: int, db: Session = Depends(get_db)) -> Book:
    statement = select(Book).where(Book.id == book_id, Book.status == PublishStatus.published)
    book = db.scalar(statement)
    if book is None:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Book not found")
    return book


@router.get("/books/{book_id}/chapters", response_model=list[ChapterSummary])
def list_chapters(book_id: int, db: Session = Depends(get_db)) -> list[Chapter]:
    get_book(book_id, db)
    statement = (
        select(Chapter)
        .where(Chapter.book_id == book_id, Chapter.status == PublishStatus.published)
        .order_by(Chapter.sort_order)
    )
    return list(db.scalars(statement))


@router.get("/chapters/{chapter_id}", response_model=ChapterRead)
def get_chapter(chapter_id: int, db: Session = Depends(get_db)) -> Chapter:
    statement = (
        select(Chapter)
        .join(Book)
        .where(
            Chapter.id == chapter_id,
            Chapter.status == PublishStatus.published,
            Book.status == PublishStatus.published,
        )
    )
    chapter = db.scalar(statement)
    if chapter is None:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Chapter not found")
    return chapter


@router.post("/admin/books", response_model=BookRead, status_code=status.HTTP_201_CREATED)
def create_book(payload: BookCreate, db: Session = Depends(get_db)) -> Book:
    book = Book(**payload.model_dump(mode="json"))
    db.add(book)
    db.commit()
    db.refresh(book)
    return book


@router.put("/admin/books/{book_id}", response_model=BookRead)
def update_book(book_id: int, payload: BookUpdate, db: Session = Depends(get_db)) -> Book:
    book = get_or_404(db, Book, book_id)
    for key, value in payload.model_dump(exclude_unset=True, mode="json").items():
        setattr(book, key, value)
    db.commit()
    db.refresh(book)
    return book


@router.post(
    "/admin/books/{book_id}/chapters",
    response_model=ChapterRead,
    status_code=status.HTTP_201_CREATED,
)
def create_chapter(book_id: int, payload: ChapterCreate, db: Session = Depends(get_db)) -> Chapter:
    get_or_404(db, Book, book_id)
    values = payload.model_dump(mode="json")
    if payload.status == PublishStatus.published:
        values["published_at"] = datetime.now(timezone.utc)
    chapter = Chapter(book_id=book_id, word_count=chapter_word_count(payload.content), **values)
    db.add(chapter)
    try:
        db.commit()
    except IntegrityError as exc:
        db.rollback()
        raise HTTPException(
            status_code=status.HTTP_409_CONFLICT,
            detail="Chapter sort_order already exists for this book",
        ) from exc
    db.refresh(chapter)
    return chapter


@router.put("/admin/chapters/{chapter_id}", response_model=ChapterRead)
def update_chapter(
    chapter_id: int, payload: ChapterUpdate, db: Session = Depends(get_db)
) -> Chapter:
    chapter = get_or_404(db, Chapter, chapter_id)
    values = payload.model_dump(exclude_unset=True, mode="json")
    if "content" in values:
        chapter.word_count = chapter_word_count(values["content"])
    if values.get("status") == PublishStatus.published and chapter.published_at is None:
        chapter.published_at = datetime.now(timezone.utc)
    for key, value in values.items():
        setattr(chapter, key, value)
    try:
        db.commit()
    except IntegrityError as exc:
        db.rollback()
        raise HTTPException(
            status_code=status.HTTP_409_CONFLICT,
            detail="Chapter sort_order already exists for this book",
        ) from exc
    db.refresh(chapter)
    return chapter
