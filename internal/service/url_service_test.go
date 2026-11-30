package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wolAnsh/Url-Shortner/internal/repository"
	"go.mongodb.org/mongo-driver/bson"
)

type mockURLRepo struct {
	lastShort      int64
	docs           map[int64]*repository.Document
	docsByOriginal map[string]*repository.Document
}

func newMockURLRepo() *mockURLRepo {
	return &mockURLRepo{
		docs:           make(map[int64]*repository.Document),
		docsByOriginal: make(map[string]*repository.Document),
	}
}

func (m *mockURLRepo) GetLastShortValue(ctx context.Context) (int64, error) {
	return m.lastShort, nil
}

func (m *mockURLRepo) InsertDocument(ctx context.Context, data bson.D) (*repository.Document, error) {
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
	m.docs[doc.ShortID] = &doc
	m.docsByOriginal[doc.Original] = &doc
	if doc.ShortID > m.lastShort {
		m.lastShort = doc.ShortID
	}
	return &doc, nil
}

func (m *mockURLRepo) GetDocument(ctx context.Context, filter bson.D) (*repository.Document, error) {
	for _, elem := range filter {
		if elem.Key == "short_id" {
			id := elem.Value.(int64)
			return m.docs[id], nil
		}
	}
	return nil, nil
}

func (m *mockURLRepo) FindByOriginal(ctx context.Context, original string) (*repository.Document, error) {
	return m.docsByOriginal[original], nil
}

func TestURLValidation(t *testing.T) {
	repo := newMockURLRepo()
	svc := NewURLService(repo)

	validURLs := []string{
		"http://example.com",
		"https://google.com/search?q=golang",
		"https://sub.domain.org/path/to/resource#anchor",
	}

	for _, u := range validURLs {
		if err := svc.ValidateURL(u); err != nil {
			t.Errorf("Expected URL %s to be valid, got: %v", u, err)
		}
	}

	invalidURLs := []string{
		"",
		"   ",
		"ftp://example.com",
		"not-a-url",
		"javascript:alert(1)",
	}

	for _, u := range invalidURLs {
		if err := svc.ValidateURL(u); err == nil {
			t.Errorf("Expected URL %q to fail validation, but it passed", u)
		}
	}
}

func TestGetShortenAndGetOriginal(t *testing.T) {
	repo := newMockURLRepo()
	svc := NewURLService(repo)
	ctx := context.Background()

	// Shorten a valid URL
	res, err := svc.GetShorten(ctx, "https://github.com/wolAnsh/Url-Shortner")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if res.Short != "1" {
		t.Errorf("Expected short key '1', got: %s", res.Short)
	}

	// Shortening same URL returns existing entry
	res2, err := svc.GetShorten(ctx, "https://github.com/wolAnsh/Url-Shortner")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if res2.Short != res.Short {
		t.Errorf("Expected existing short key %s, got %s", res.Short, res2.Short)
	}

	// Retrieve original URL
	doc, err := svc.GetOriginal(ctx, res.Short)
	if err != nil {
		t.Fatalf("Unexpected error retrieving: %v", err)
	}
	if doc.Original != "https://github.com/wolAnsh/Url-Shortner" {
		t.Errorf("Original URL mismatch: got %s", doc.Original)
	}

	// Non-existent key should return ErrNotFound
	_, err = svc.GetOriginal(ctx, "999")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("Expected ErrNotFound, got: %v", err)
	}
}
