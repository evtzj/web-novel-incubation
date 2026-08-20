package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"web-novel-incubation/backend/internal/config"
	"web-novel-incubation/backend/internal/database"
	"web-novel-incubation/backend/internal/domain"
	httpserver "web-novel-incubation/backend/internal/http"
	"web-novel-incubation/backend/internal/work"
)

func testRouter(t *testing.T) http.Handler {
	t.Helper()
	db, err := gorm.Open(
		sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)},
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := database.SeedDemo(db); err != nil {
		t.Fatal(err)
	}
	repository := work.NewRepository(db)
	service := work.NewService(repository)
	handler := work.NewHandler(service)
	return httpserver.NewRouter(
		config.Config{AppEnv: "test", CORSOrigins: []string{"http://localhost:5173"}},
		handler,
	)
}

func perform(router http.Handler, method, path string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestPublicReadingFlows(t *testing.T) {
	router := testRouter(t)

	worksResponse := perform(router, http.MethodGet, "/api/works")
	if worksResponse.Code != http.StatusOK {
		t.Fatalf("works status = %d", worksResponse.Code)
	}
	var works []domain.Work
	if err := json.Unmarshal(worksResponse.Body.Bytes(), &works); err != nil {
		t.Fatal(err)
	}
	if len(works) != 6 {
		t.Fatalf("works count = %d, want 6", len(works))
	}

	rankingResponse := perform(router, http.MethodGet, "/api/rankings?content_type=comic&limit=2")
	var ranking []domain.Work
	if err := json.Unmarshal(rankingResponse.Body.Bytes(), &ranking); err != nil {
		t.Fatal(err)
	}
	if len(ranking) != 2 || ranking[0].ViewCount < ranking[1].ViewCount {
		t.Fatalf("ranking is not ordered by popularity: %#v", ranking)
	}

	novelsResponse := perform(router, http.MethodGet, "/api/works?content_type=novel")
	var novels []domain.Work
	if err := json.Unmarshal(novelsResponse.Body.Bytes(), &novels); err != nil {
		t.Fatal(err)
	}
	for _, item := range novels {
		if item.ContentType != domain.ContentNovel {
			t.Fatalf("unexpected type %q", item.ContentType)
		}
	}

	if response := perform(router, http.MethodGet, "/api/works/1/catalog"); response.Code != http.StatusOK {
		t.Fatalf("novel catalog status = %d", response.Code)
	}
	if response := perform(router, http.MethodGet, "/api/chapters/1"); response.Code != http.StatusOK {
		t.Fatalf("chapter status = %d", response.Code)
	}
	if response := perform(router, http.MethodGet, "/api/works/2/catalog"); response.Code != http.StatusOK {
		t.Fatalf("comic catalog status = %d", response.Code)
	}

	episodeResponse := perform(router, http.MethodGet, "/api/comic-episodes/1")
	if episodeResponse.Code != http.StatusOK {
		t.Fatalf("episode status = %d", episodeResponse.Code)
	}
	var episode domain.ComicEpisode
	if err := json.Unmarshal(episodeResponse.Body.Bytes(), &episode); err != nil {
		t.Fatal(err)
	}
	if len(episode.Pages) != 3 {
		t.Fatalf("comic pages = %d, want 3", len(episode.Pages))
	}
}

func TestErrorsUseStableShape(t *testing.T) {
	router := testRouter(t)
	response := perform(router, http.MethodGet, "/api/works/not-a-number")
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", response.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["code"] != "INVALID_ID" || body["message"] == nil {
		t.Fatalf("unexpected error: %#v", body)
	}
}
