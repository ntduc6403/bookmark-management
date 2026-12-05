package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ntduc6403/bookmark-management/internal/service"
	"github.com/rs/zerolog/log"
)

type ShortenURLRequest struct {
	ExpTime int    `json:"exp"`
	URL     string `json:"url" binding:"required,url"`
}

type ShortenURLResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type ShortenURL interface {
	Shorten(c *gin.Context)
	Redirect(c *gin.Context)
}
type shortenURLHandler struct {
	service service.ShortenUrl
}

func NewShortenURLHandler(svc service.ShortenUrl) ShortenURL {
	return &shortenURLHandler{
		service: svc,
	}
}

// Shorten handles shortening a long URL into a short code.
// @Summary Shorten URL
// @Description Shortens a given URL with an optional expiration time in seconds.
// @Tags Links
// @Accept json
// @Produce json
// @Param request body ShortenURLRequest true "Shorten URL request payload"
// @Success 200 {object} ShortenURLResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/links/shorten [post]
func (h *shortenURLHandler) Shorten(c *gin.Context) {
	var req ShortenURLRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request body",
		})
		return
	}

	if req.ExpTime < 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Expiration time must not be negative",
		})
		return
	}
	code, err := h.service.ShortenUrl(
		c,
		req.URL,
		req.ExpTime,
	)
	if err != nil {
		log.Error().Err(err).Str("from", "handler.shorten.Shorten").Msg("failed to shorten url")

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal Server Error",
		})
		return
	}

	c.JSON(http.StatusOK, ShortenURLResponse{
		Code:    code,
		Message: "Shorten URL generated successfully!",
	})
}

// @Summary      Redirect to original URL
// @Description  Redirect user to the original long URL using the shortened code
// @Tags         Links
// @Accept json
// @Produce json
// @Param code path string true "Shorten code"
// @Success 302
// @Router       /v1/links/redirect/{code} [get]
func (h *shortenURLHandler) Redirect(c *gin.Context) {
	code := c.Param("code")

	if code == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "code is required"})

	}
	url, err := h.service.GetURL(c, code)

	if err != nil {
		if errors.Is(err, service.UrlNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "url not found",
			})
			return
		}

		log.Error().Err(err).Str("from", "handler.shorten.Redirect").Msg("failed to get url from code")
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal Server Error",
		})
		return
	}
	c.Redirect(http.StatusFound, url)
}
