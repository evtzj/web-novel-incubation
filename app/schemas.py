from __future__ import annotations

from datetime import datetime
from typing import Optional

from pydantic import BaseModel, ConfigDict, Field, HttpUrl

from app.models import PublishStatus


class BookCreate(BaseModel):
    title: str = Field(min_length=1, max_length=200)
    cover_url: Optional[HttpUrl] = None
    description: str = ""
    author_name: str = Field(min_length=1, max_length=100)
    category: Optional[str] = Field(default=None, max_length=50)
    status: PublishStatus = PublishStatus.draft


class BookUpdate(BaseModel):
    title: Optional[str] = Field(default=None, min_length=1, max_length=200)
    cover_url: Optional[HttpUrl] = None
    description: Optional[str] = None
    author_name: Optional[str] = Field(default=None, min_length=1, max_length=100)
    category: Optional[str] = Field(default=None, max_length=50)
    status: Optional[PublishStatus] = None


class BookRead(BaseModel):
    model_config = ConfigDict(from_attributes=True)

    id: int
    title: str
    cover_url: Optional[str]
    description: str
    author_name: str
    category: Optional[str]
    status: PublishStatus
    created_at: datetime
    updated_at: datetime


class ChapterCreate(BaseModel):
    title: str = Field(min_length=1, max_length=200)
    sort_order: int = Field(ge=1)
    content: str = ""
    status: PublishStatus = PublishStatus.draft


class ChapterUpdate(BaseModel):
    title: Optional[str] = Field(default=None, min_length=1, max_length=200)
    sort_order: Optional[int] = Field(default=None, ge=1)
    content: Optional[str] = None
    status: Optional[PublishStatus] = None


class ChapterSummary(BaseModel):
    model_config = ConfigDict(from_attributes=True)

    id: int
    book_id: int
    title: str
    sort_order: int
    word_count: int
    published_at: Optional[datetime]


class ChapterRead(ChapterSummary):
    content: str
    status: PublishStatus
    created_at: datetime
    updated_at: datetime
