package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/wolAnsh/Url-Shortner/base62"
	"github.com/wolAnsh/Url-Shortner/internal/repository"
	"go.mongodb.org/mongo-driver/bson"
)

var (
	ErrNotFound       = errors.New("url not found")
	ErrInvalidURL     = errors.New("invalid original url: must be a valid http or https url")
	ErrInvalidShortID = errors.New("invalid short url key")
)

type URLRequest struct {
	Short    string `json:"short"`
	Original string `json:"original"`
}

type URLResponse struct {
	Short    string `json:"short"`
	Original string `json:"original"`
}

type URLRepository interface {
	GetLastShortValue(ctx context.Context) (int64, error)
	InsertDocument(ctx context.Context, data bson.D) (*repository.Document, error)
	GetDocument(ctx context.Context, filter bson.D) (*repository.Document, error)
	FindByOriginal(ctx context.Context, original string) (*repository.Document, error)
}

type URLService struct {
	repo    URLRepository
	encoder base62.Base62
}

func NewURLService(repo URLRepository) *URLService {
	return &URLService{
		repo:    repo,
		encoder: base62.New(),
	}
}

func (s *URLService) ValidateURL(rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ErrInvalidURL
	}
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ErrInvalidURL
	}
	return nil
}

func (s *URLService) GetShorten(ctx context.Context, original string) (*URLResponse, error) {
	original = strings.TrimSpace(original)
	if err := s.ValidateURL(original); err != nil {
		return nil, err
	}

	// If already shortened, return existing document
	existing, err := s.repo.FindByOriginal(ctx, original)
	if err == nil && existing != nil {
		return &URLResponse{
			Short:    existing.Short,
			Original: existing.Original,
		}, nil
	}

	lastShort, err := s.repo.GetLastShortValue(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve sequence: %w", err)
	}

	nextSeq := lastShort + 1
	shortValue := s.encoder.EncodeBase62(nextSeq)

	data := bson.D{
		{Key: "short_id", Value: nextSeq},
		{Key: "short", Value: shortValue},
		{Key: "original", Value: original},
		{Key: "createdAt", Value: time.Now()},
	}

	result, err := s.repo.InsertDocument(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("failed to insert document: %w", err)
	}

	return &URLResponse{
		Short:    result.Short,
		Original: result.Original,
	}, nil
}

func (s *URLService) GetOriginal(ctx context.Context, shortKey string) (*repository.Document, error) {
	shortKey = strings.TrimSpace(shortKey)
	if shortKey == "" {
		return nil, ErrInvalidShortID
	}

	decodedID, err := s.encoder.DecodeBase62(shortKey)
	if err != nil {
		return nil, ErrInvalidShortID
	}

	filter := bson.D{{Key: "short_id", Value: decodedID}}
	doc, err := s.repo.GetDocument(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("database query failed: %w", err)
	}
	if doc == nil {
		return nil, ErrNotFound
	}

	return doc, nil
}
