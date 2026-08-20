package work

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"web-novel-incubation/backend/internal/domain"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrConflict     = errors.New("resource conflict")
	ErrWrongType    = errors.New("content does not match work type")
)

type Service struct{ repository *Repository }

func NewService(repository *Repository) *Service { return &Service{repository: repository} }

func (s *Service) ListWorks(contentType *domain.ContentType, offset, limit int) ([]domain.Work, error) {
	return s.repository.ListWorks(contentType, offset, limit)
}

func (s *Service) Rankings(contentType *domain.ContentType, limit int) ([]domain.Work, error) {
	return s.repository.Rankings(contentType, limit)
}

func (s *Service) Work(id uint) (domain.Work, error) { return s.repository.PublishedWork(id) }

func (s *Service) Catalog(id uint) ([]CatalogItem, error) {
	item, err := s.repository.PublishedWork(id)
	if err != nil {
		return nil, err
	}
	result := make([]CatalogItem, 0)
	if item.ContentType == domain.ContentNovel {
		chapters, err := s.repository.Chapters(id, true)
		if err != nil {
			return nil, err
		}
		for _, chapter := range chapters {
			result = append(result, CatalogItem{ID: chapter.ID, Title: chapter.Title, SortOrder: chapter.SortOrder, PublishedAt: chapter.PublishedAt, ContentType: domain.ContentNovel})
		}
	} else {
		episodes, err := s.repository.Episodes(id, true)
		if err != nil {
			return nil, err
		}
		for _, episode := range episodes {
			result = append(result, CatalogItem{ID: episode.ID, Title: episode.Title, SortOrder: episode.SortOrder, PublishedAt: episode.PublishedAt, ContentType: domain.ContentComic})
		}
	}
	return result, nil
}

func (s *Service) Chapter(id uint) (domain.Chapter, error) { return s.repository.PublishedChapter(id) }
func (s *Service) Episode(id uint) (domain.ComicEpisode, error) {
	return s.repository.PublishedEpisode(id)
}

func (s *Service) NovelChapters(id uint) ([]domain.Chapter, error) {
	item, err := s.repository.PublishedWork(id)
	if err != nil {
		return nil, err
	}
	if item.ContentType != domain.ContentNovel {
		return nil, ErrNotFound
	}
	return s.repository.Chapters(id, true)
}

func (s *Service) CreateWork(input WorkInput) (domain.Work, error) {
	if !input.ContentType.Valid() || !input.Status.Valid() {
		return domain.Work{}, ErrInvalidInput
	}
	item := domain.Work{Title: strings.TrimSpace(input.Title), CoverURL: input.CoverURL, Description: input.Description, AuthorName: strings.TrimSpace(input.AuthorName), Category: input.Category, ContentType: input.ContentType, Status: input.Status}
	if item.Title == "" || item.AuthorName == "" {
		return domain.Work{}, ErrInvalidInput
	}
	return item, mapWriteError(s.repository.CreateWork(&item))
}

func (s *Service) UpdateWork(id uint, input WorkPatch) (domain.Work, error) {
	item, err := s.repository.Work(id)
	if err != nil {
		return item, err
	}
	if input.Title != nil {
		item.Title = strings.TrimSpace(*input.Title)
	}
	if input.CoverURL != nil {
		item.CoverURL = input.CoverURL
	}
	if input.Description != nil {
		item.Description = *input.Description
	}
	if input.AuthorName != nil {
		item.AuthorName = strings.TrimSpace(*input.AuthorName)
	}
	if input.Category != nil {
		item.Category = input.Category
	}
	if input.ContentType != nil {
		if !input.ContentType.Valid() {
			return item, ErrInvalidInput
		}
		item.ContentType = *input.ContentType
	}
	if input.Status != nil {
		if !input.Status.Valid() {
			return item, ErrInvalidInput
		}
		item.Status = *input.Status
	}
	if item.Title == "" || item.AuthorName == "" {
		return item, ErrInvalidInput
	}
	return item, mapWriteError(s.repository.SaveWork(&item))
}

func (s *Service) CreateChapter(workID uint, input ChapterInput) (domain.Chapter, error) {
	parent, err := s.repository.Work(workID)
	if err != nil {
		return domain.Chapter{}, err
	}
	if parent.ContentType != domain.ContentNovel {
		return domain.Chapter{}, ErrWrongType
	}
	if !input.Status.Valid() || input.SortOrder < 1 {
		return domain.Chapter{}, ErrInvalidInput
	}
	item := domain.Chapter{WorkID: workID, Title: strings.TrimSpace(input.Title), SortOrder: input.SortOrder, Content: input.Content, WordCount: countText(input.Content), Status: input.Status}
	if input.Status == domain.StatusPublished {
		now := time.Now().UTC()
		item.PublishedAt = &now
	}
	return item, mapWriteError(s.repository.CreateChapter(&item))
}

func (s *Service) UpdateChapter(id uint, input ChapterPatch) (domain.Chapter, error) {
	item, err := s.repository.Chapter(id)
	if err != nil {
		return item, err
	}
	if input.Title != nil {
		item.Title = strings.TrimSpace(*input.Title)
	}
	if input.SortOrder != nil {
		item.SortOrder = *input.SortOrder
	}
	if input.Content != nil {
		item.Content = *input.Content
		item.WordCount = countText(*input.Content)
	}
	if input.Status != nil {
		if !input.Status.Valid() {
			return item, ErrInvalidInput
		}
		if *input.Status == domain.StatusPublished && item.PublishedAt == nil {
			now := time.Now().UTC()
			item.PublishedAt = &now
		}
		item.Status = *input.Status
	}
	if item.Title == "" || item.SortOrder < 1 {
		return item, ErrInvalidInput
	}
	return item, mapWriteError(s.repository.SaveChapter(&item))
}

func (s *Service) CreateEpisode(workID uint, input ComicEpisodeInput) (domain.ComicEpisode, error) {
	parent, err := s.repository.Work(workID)
	if err != nil {
		return domain.ComicEpisode{}, err
	}
	if parent.ContentType != domain.ContentComic {
		return domain.ComicEpisode{}, ErrWrongType
	}
	if !input.Status.Valid() || input.SortOrder < 1 {
		return domain.ComicEpisode{}, ErrInvalidInput
	}
	item := domain.ComicEpisode{WorkID: workID, Title: strings.TrimSpace(input.Title), SortOrder: input.SortOrder, Status: input.Status}
	if input.Status == domain.StatusPublished {
		now := time.Now().UTC()
		item.PublishedAt = &now
	}
	for _, page := range input.Pages {
		item.Pages = append(item.Pages, domain.ComicPage{ImageURL: page.ImageURL, PageOrder: page.PageOrder})
	}
	return item, mapWriteError(s.repository.CreateEpisode(&item))
}

func countText(value string) int { return len([]rune(strings.Join(strings.Fields(value), ""))) }

func mapWriteError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(strings.ToLower(err.Error()), "unique") {
		return ErrConflict
	}
	return err
}
