package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo"
	"github.com/wolAnsh/Url-Shortner/internal/service"
)

type Handler struct {
	urlService *service.URLService
}

func NewHandler(urlService *service.URLService) *Handler {
	return &Handler{urlService: urlService}
}

type Response struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

type URLRequest struct {
	Short    string `json:"short"`
	Original string `json:"original"`
}

type URLResponse struct {
	Short    string `json:"short"`
	Original string `json:"original"`
}

func (h *Handler) HealthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, Response{
		OK:      true,
		Message: "service is healthy",
	})
}

func (h *Handler) ShortURL(c echo.Context) error {
	req := new(URLRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, Response{OK: false, Message: "Invalid request payload"})
	}

	shortURL, err := h.urlService.GetShorten(c.Request().Context(), req.Original)
	if err != nil {
		if errors.Is(err, service.ErrInvalidURL) {
			return c.JSON(http.StatusBadRequest, Response{OK: false, Message: err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, Response{OK: false, Message: "Failed to shorten URL"})
	}

	return c.JSON(http.StatusOK, shortURL)
}

func (h *Handler) Redirect(c echo.Context) error {
	shortKey := c.Param("redirect")
	if shortKey == "favicon.ico" || shortKey == "robots.txt" {
		return c.NoContent(http.StatusNotFound)
	}

	originalData, err := h.urlService.GetOriginal(c.Request().Context(), shortKey)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) || errors.Is(err, service.ErrInvalidShortID) {
			return c.JSON(http.StatusNotFound, Response{OK: false, Message: "URL not found"})
		}
		return c.JSON(http.StatusInternalServerError, Response{OK: false, Message: "Failed to retrieve URL"})
	}

	return c.Redirect(http.StatusMovedPermanently, originalData.Original)
}

func (h *Handler) GetOriginalURL(c echo.Context) error {
	req := new(URLRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, Response{OK: false, Message: "Invalid request payload"})
	}

	originalURL, err := h.urlService.GetOriginal(c.Request().Context(), req.Short)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) || errors.Is(err, service.ErrInvalidShortID) {
			return c.JSON(http.StatusNotFound, Response{OK: false, Message: "URL not found"})
		}
		return c.JSON(http.StatusInternalServerError, Response{OK: false, Message: "Failed to retrieve URL"})
	}

	return c.JSON(http.StatusOK, &URLResponse{
		Original: originalURL.Original,
		Short:    req.Short,
	})
}
