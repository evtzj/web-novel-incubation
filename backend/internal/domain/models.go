package domain

import "time"

type ContentType string

const (
	ContentNovel ContentType = "novel"
	ContentComic ContentType = "comic"
)

func (t ContentType) Valid() bool { return t == ContentNovel || t == ContentComic }

type PublishStatus string

const (
	StatusDraft     PublishStatus = "draft"
	StatusPublished PublishStatus = "published"
)

func (s PublishStatus) Valid() bool { return s == StatusDraft || s == StatusPublished }

type Work struct {
	ID            uint          `json:"id" gorm:"primaryKey"`
	Title         string        `json:"title" gorm:"size:200;not null;index"`
	CoverURL      *string       `json:"cover_url" gorm:"size:1000"`
	Description   string        `json:"description" gorm:"type:text;not null"`
	AuthorName    string        `json:"author_name" gorm:"size:100;not null"`
	Category      *string       `json:"category" gorm:"size:50;index"`
	ContentType   ContentType   `json:"content_type" gorm:"size:20;not null;index"`
	Status        PublishStatus `json:"status" gorm:"size:20;not null;index"`
	ViewCount     int64         `json:"view_count" gorm:"not null;default:0;index"`
	FavoriteCount int64         `json:"favorite_count" gorm:"not null;default:0"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`

	Chapters      []Chapter      `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	ComicEpisodes []ComicEpisode `json:"-" gorm:"constraint:OnDelete:CASCADE"`
}

type Chapter struct {
	ID          uint          `json:"id" gorm:"primaryKey"`
	WorkID      uint          `json:"book_id" gorm:"not null;uniqueIndex:ux_chapter_work_order"`
	Title       string        `json:"title" gorm:"size:200;not null"`
	SortOrder   int           `json:"sort_order" gorm:"not null;uniqueIndex:ux_chapter_work_order"`
	Content     string        `json:"content" gorm:"type:text;not null"`
	WordCount   int           `json:"word_count" gorm:"not null"`
	Status      PublishStatus `json:"status" gorm:"size:20;not null;index"`
	PublishedAt *time.Time    `json:"published_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type ComicEpisode struct {
	ID          uint          `json:"id" gorm:"primaryKey"`
	WorkID      uint          `json:"book_id" gorm:"not null;uniqueIndex:ux_episode_work_order"`
	Title       string        `json:"title" gorm:"size:200;not null"`
	SortOrder   int           `json:"sort_order" gorm:"not null;uniqueIndex:ux_episode_work_order"`
	Status      PublishStatus `json:"status" gorm:"size:20;not null;index"`
	PublishedAt *time.Time    `json:"published_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	Pages       []ComicPage   `json:"pages" gorm:"foreignKey:EpisodeID;constraint:OnDelete:CASCADE"`
}

type ComicPage struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	EpisodeID uint   `json:"episode_id" gorm:"not null;uniqueIndex:ux_page_episode_order"`
	ImageURL  string `json:"image_url" gorm:"size:1000;not null"`
	PageOrder int    `json:"page_order" gorm:"not null;uniqueIndex:ux_page_episode_order"`
}
