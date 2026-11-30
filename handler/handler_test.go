package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo"
	"github.com/wolAnsh/Url-Shortner/internal/repository"
	"github.com/wolAnsh/Url-Shortner/internal/service"
	"go.mongodb.org/mongo-driver/bson"
)

type mockRepo struct {
	lastShort int64
	data      map[int64]*repository.Document
	byOrig    map[string]*repository.Document
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		data:   make(map[int64]*repository.Document),
		byOrig: make(map[string]*repository.Document),
	}
}

func (m *mockRepo) GetLastShortValue(ctx context.Context) (int64, error) {
	return m.lastShort, nil
}

func (m *mockRepo) InsertDocument(ctx context.Context, data bson.D) (*repository.Document, error) {
	var doc repository.Document
	for _, elem := range data {
		switch elem.Key {
		case "short_id":
			doc.ShortID = elem.Value.(int64)
		case "short":
			doc.Short = elem.Value.(string)
		case "original":
			doc.Original = elem.Value.(string)
		case "createdAt":
			doc.CreatedAt = elem.Value.(time.Time)
		}
	}
	m.data[doc.ShortID] = &doc
	m.byOrig[doc.Original] = &doc
	if doc.ShortID > m.lastShort {
		m.lastShort = doc.ShortID
	}
	return &doc, nil
}

func (m *mockRepo) GetDocument(ctx context.Context, filter bson.D) (*repository.Document, error) {
	for _, elem := range filter {
		if elem.Key == "short_id" {
			id := elem.Value.(int64)
			return m.data[id], nil
		}
	}
	return nil, nil
}

func (m *mockRepo) FindByOriginal(ctx context.Context, original string) (*repository.Document, error) {
	return m.byOrig[original], nil
}

func setupEchoHandler() (*echo.Echo, *Handler) {
	e := echo.New()
	repo := newMockRepo()
	svc := service.NewURLService(repo)
	h := NewHandler(svc)
	return e, h
}

func TestHealthCheck(t *testing.T) {
	e, h := setupEchoHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.HealthCheck(c); err != nil {
		t.Fatalf("HealthCheck failed: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

func TestShortURLAndRedirect(t *testing.T) {
	e, h := setupEchoHandler()

	// 1. Create short URL
	reqBody := `{"original": "https://example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/short", bytes.NewBufferString(reqBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.ShortURL(c); err != nil {
		t.Fatalf("ShortURL error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var shortRes URLResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &shortRes); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	if shortRes.Short == "" {
		t.Fatalf("Expected short key to be non-empty")
	}

	// 2. Redirect to original
	redirectReq := httptest.NewRequest(http.MethodGet, "/"+shortRes.Short, nil)
	redirectRec := httptest.NewRecorder()
	rc := e.NewContext(redirectReq, redirectRec)
	rc.SetParamNames("redirect")
	rc.SetParamValues(shortRes.Short)

	if err := h.Redirect(rc); err != nil {
		t.Fatalf("Redirect error: %v", err)
	}
	if redirectRec.Code != http.StatusMovedPermanently {
		t.Errorf("Expected 301, got %d", redirectRec.Code)
	}
	location := redirectRec.Header().Get("Location")
	if location != "https://example.com" {
		t.Errorf("Expected redirect to https://example.com, got %s", location)
	}
}

func TestInvalidURLInput(t *testing.T) {
	e, h := setupEchoHandler()

	reqBody := `{"original": "ftp://bad-scheme.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/short", bytes.NewBufferString(reqBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.ShortURL(c); err != nil {
		t.Fatalf("ShortURL error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 for bad scheme, got %d", rec.Code)
	}
}
