package work

import (
	"errors"

	"gorm.io/gorm"

	"web-novel-incubation/backend/internal/domain"
)

var ErrNotFound = errors.New("resource not found")

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ListWorks(contentType *domain.ContentType, offset, limit int) ([]domain.Work, error) {
	query := r.db.Where("status = ?", domain.StatusPublished)
	if contentType != nil {
		query = query.Where("content_type = ?", *contentType)
	}
	var works []domain.Work
	return works, query.Order("updated_at DESC").Offset(offset).Limit(limit).Find(&works).Error
}

func (r *Repository) Rankings(contentType *domain.ContentType, limit int) ([]domain.Work, error) {
	query := r.db.Where("status = ?", domain.StatusPublished)
	if contentType != nil {
		query = query.Where("content_type = ?", *contentType)
	}
	var works []domain.Work
	return works, query.Order("view_count DESC, favorite_count DESC, id ASC").Limit(limit).Find(&works).Error
}

func (r *Repository) PublishedWork(id uint) (domain.Work, error) {
	var item domain.Work
	err := r.db.Where("id = ? AND status = ?", id, domain.StatusPublished).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return item, ErrNotFound
	}
	return item, err
}

func (r *Repository) Work(id uint) (domain.Work, error) {
	var item domain.Work
	err := r.db.First(&item, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return item, ErrNotFound
	}
	return item, err
}

func (r *Repository) Chapters(workID uint, publishedOnly bool) ([]domain.Chapter, error) {
	query := r.db.Where("work_id = ?", workID)
	if publishedOnly {
		query = query.Where("status = ?", domain.StatusPublished)
	}
	var items []domain.Chapter
	return items, query.Order("sort_order ASC").Find(&items).Error
}

func (r *Repository) Episodes(workID uint, publishedOnly bool) ([]domain.ComicEpisode, error) {
	query := r.db.Where("work_id = ?", workID)
	if publishedOnly {
		query = query.Where("status = ?", domain.StatusPublished)
	}
	var items []domain.ComicEpisode
	return items, query.Order("sort_order ASC").Find(&items).Error
}

func (r *Repository) PublishedChapter(id uint) (domain.Chapter, error) {
	var item domain.Chapter
	err := r.db.Table("chapters").Select("chapters.*").Joins("JOIN works ON works.id = chapters.work_id").
		Where("chapters.id = ? AND chapters.status = ? AND works.status = ? AND works.content_type = ?", id, domain.StatusPublished, domain.StatusPublished, domain.ContentNovel).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return item, ErrNotFound
	}
	return item, err
}

func (r *Repository) PublishedEpisode(id uint) (domain.ComicEpisode, error) {
	var item domain.ComicEpisode
	err := r.db.Table("comic_episodes").Select("comic_episodes.*").Joins("JOIN works ON works.id = comic_episodes.work_id").
		Where("comic_episodes.id = ? AND comic_episodes.status = ? AND works.status = ? AND works.content_type = ?", id, domain.StatusPublished, domain.StatusPublished, domain.ContentComic).
		Preload("Pages", func(db *gorm.DB) *gorm.DB { return db.Order("page_order ASC") }).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return item, ErrNotFound
	}
	return item, err
}

func (r *Repository) CreateWork(item *domain.Work) error       { return r.db.Create(item).Error }
func (r *Repository) SaveWork(item *domain.Work) error         { return r.db.Save(item).Error }
func (r *Repository) CreateChapter(item *domain.Chapter) error { return r.db.Create(item).Error }
func (r *Repository) Chapter(id uint) (domain.Chapter, error) {
	var item domain.Chapter
	err := r.db.First(&item, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return item, ErrNotFound
	}
	return item, err
}
func (r *Repository) SaveChapter(item *domain.Chapter) error        { return r.db.Save(item).Error }
func (r *Repository) CreateEpisode(item *domain.ComicEpisode) error { return r.db.Create(item).Error }
