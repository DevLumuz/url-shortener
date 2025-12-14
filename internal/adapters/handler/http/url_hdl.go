package http

import (
	"net/http"
	"time"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/services"
	"url-shortener/pkg"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	urlService *services.UrlService
}

func NewHandler(s *services.UrlService) *Handler {
	return &Handler{urlService: s}

}

func (s *Handler) SaveUrl(c *gin.Context) {
	var req RequestUrl
	if pkg.HandleValidationError(c, c.ShouldBind(&req)) {
		return // el validador responde
	}
	newURL := domain.Url{
		OriginalUrl: req.OriginalUrl,
		CreatedAT:   time.Now().UTC(),
		UpdateAT:    time.Now().UTC(),
	}
	shortUrl, id, err := s.urlService.Save(c.Request.Context(), newURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "no se puedo generar la short_url",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, ResponseUrl{
		UrlID:       id,
		ShortUrl:    "http://localhost:8080/" + shortUrl,
		OriginalUrl: req.OriginalUrl,
	})

}

func (s *Handler) ShortUrl(c *gin.Context) {
	shortUrl := c.Param("short_url")

	if shortUrl == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "short_url required",
		})
		return
	}
	redisUrl, err := s.urlService.Get(c.Request.Context(), shortUrl)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "short_url not valid",
		})
		return
	}
	// Redirect permanente (SEO friendly)
	c.Redirect(http.StatusMovedPermanently, redisUrl.OriginalUrl)

}

func (s *Handler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "ok",
	})
}
