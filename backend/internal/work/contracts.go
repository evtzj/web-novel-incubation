package work

import (
	"time"

	"web-novel-incubation/backend/internal/domain"
)

type WorkInput struct {
	Title       string               `json:"title" binding:"required,max=200"`
	CoverURL    *string              `json:"cover_url" binding:"omitempty,max=1000"`
	Description string               `json:"description"`
	AuthorName  string               `json:"author_name" binding:"required,max=100"`
	Category    *string              `json:"category" binding:"omitempty,max=50"`
	ContentType domain.ContentType   `json:"content_type" binding:"required"`
	Status      domain.PublishStatus `json:"status" binding:"required"`
}

type WorkPatch struct {
	Title       *string               `json:"title" binding:"omitempty,max=200"`
	CoverURL    *string               `json:"cover_url" binding:"omitempty,max=1000"`
	Description *string               `json:"description"`
	AuthorName  *string               `json:"author_name" binding:"omitempty,max=100"`
	Category    *string               `json:"category" binding:"omitempty,max=50"`
	ContentType *domain.ContentType   `json:"content_type"`
	Status      *domain.PublishStatus `json:"status"`
}

type ChapterInput struct {
	Title     string               `json:"title" binding:"required,max=200"`
	SortOrder int                  `json:"sort_order" binding:"required,min=1"`
	Content   string               `json:"content"`
	Status    domain.PublishStatus `json:"status" binding:"required"`
}

type ChapterPatch struct {
	Title     *string               `json:"title" binding:"omitempty,max=200"`
	SortOrder *int                  `json:"sort_order" binding:"omitempty,min=1"`
	Content   *string               `json:"content"`
	Status    *domain.PublishStatus `json:"status"`
}

type ComicPageInput struct {
	ImageURL  string `json:"image_url" binding:"required,max=1000"`
	PageOrder int    `json:"page_order" binding:"required,min=1"`
}

type ComicEpisodeInput struct {
	Title     string               `json:"title" binding:"required,max=200"`
	SortOrder int                  `json:"sort_order" binding:"required,min=1"`
	Status    domain.PublishStatus `json:"status" binding:"required"`
	Pages     []ComicPageInput     `json:"pages" binding:"dive"`
}

type CatalogItem struct {
	ID          uint               `json:"id"`
	Title       string             `json:"title"`
	SortOrder   int                `json:"sort_order"`
	PublishedAt *time.Time         `json:"published_at"`
	ContentType domain.ContentType `json:"content_type"`
}
