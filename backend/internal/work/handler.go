package work

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"web-novel-incubation/backend/internal/domain"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) RegisterPublic(group *gin.RouterGroup) {
	group.GET("/works", h.listWorks)
	group.GET("/rankings", h.rankings)
	group.GET("/works/:id", h.getWork)
	group.GET("/works/:id/catalog", h.getCatalog)
	group.GET("/chapters/:id", h.getChapter)
	group.GET("/comic-episodes/:id", h.getEpisode)

	// Compatibility routes retained while the frontend contract moves to Work.
	group.GET("/books", h.listWorks)
	group.GET("/books/:id", h.getWork)
	group.GET("/books/:id/chapters", h.getNovelCatalog)
}

func (h *Handler) rankings(c *gin.Context) {
	contentType, ok := optionalContentType(c)
	if !ok {
		return
	}
	items, err := h.service.Rankings(contentType, queryInt(c, "limit", 10, 1, 50))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) RegisterAdmin(group *gin.RouterGroup) {
	group.POST("/works", h.createWork)
	group.PUT("/works/:id", h.updateWork)
	group.POST("/works/:id/chapters", h.createChapter)
	group.POST("/works/:id/comic-episodes", h.createEpisode)

	group.POST("/books", h.createWork)
	group.PUT("/books/:id", h.updateWork)
	group.POST("/books/:id/chapters", h.createChapter)
	group.PUT("/chapters/:id", h.updateChapter)
}

func (h *Handler) listWorks(c *gin.Context) {
	contentType, ok := optionalContentType(c)
	if !ok {
		return
	}
	offset := queryInt(c, "offset", 0, 0, 1_000_000)
	limit := queryInt(c, "limit", 20, 1, 100)
	items, err := h.service.ListWorks(contentType, offset, limit)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func optionalContentType(c *gin.Context) (*domain.ContentType, bool) {
	value := c.Query("content_type")
	if value == "" {
		return nil, true
	}
	parsed := domain.ContentType(value)
	if !parsed.Valid() {
		writeError(c, http.StatusUnprocessableEntity, "INVALID_CONTENT_TYPE", "content_type must be novel or comic")
		return nil, false
	}
	return &parsed, true
}

func (h *Handler) getWork(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.Work(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) getCatalog(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	items, err := h.service.Catalog(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) getNovelCatalog(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	chapters, err := h.service.NovelChapters(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, chapters)
}

func (h *Handler) getChapter(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.Chapter(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) getEpisode(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	item, err := h.service.Episode(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) createWork(c *gin.Context) {
	var input WorkInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusUnprocessableEntity, "INVALID_REQUEST", err.Error())
		return
	}
	item, err := h.service.CreateWork(input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) updateWork(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var input WorkPatch
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusUnprocessableEntity, "INVALID_REQUEST", err.Error())
		return
	}
	item, err := h.service.UpdateWork(id, input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) createChapter(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var input ChapterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusUnprocessableEntity, "INVALID_REQUEST", err.Error())
		return
	}
	item, err := h.service.CreateChapter(id, input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) updateChapter(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var input ChapterPatch
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusUnprocessableEntity, "INVALID_REQUEST", err.Error())
		return
	}
	item, err := h.service.UpdateChapter(id, input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) createEpisode(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var input ComicEpisodeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		writeError(c, http.StatusUnprocessableEntity, "INVALID_REQUEST", err.Error())
		return
	}
	item, err := h.service.CreateEpisode(id, input)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func pathID(c *gin.Context) (uint, bool) {
	value, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || value == 0 {
		writeError(c, http.StatusBadRequest, "INVALID_ID", "id must be a positive integer")
		return 0, false
	}
	return uint(value), true
}

func queryInt(c *gin.Context, key string, fallback, min, max int) int {
	value, err := strconv.Atoi(c.DefaultQuery(key, strconv.Itoa(fallback)))
	if err != nil || value < min {
		return fallback
	}
	if value > max {
		return max
	}
	return value
}

func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeError(c, http.StatusNotFound, "NOT_FOUND", "resource not found")
	case errors.Is(err, ErrInvalidInput):
		writeError(c, http.StatusUnprocessableEntity, "INVALID_REQUEST", "request data is invalid")
	case errors.Is(err, ErrWrongType):
		writeError(c, http.StatusUnprocessableEntity, "WRONG_CONTENT_TYPE", "content does not match work type")
	case errors.Is(err, ErrConflict):
		writeError(c, http.StatusConflict, "RESOURCE_CONFLICT", "sort order already exists")
	default:
		writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}

func writeError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"code": code, "message": message})
}
