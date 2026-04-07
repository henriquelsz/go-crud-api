package rest

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/henriquelsz/go-crud-api/internal/domain"
	"github.com/henriquelsz/go-crud-api/internal/ports/in"
	"github.com/henriquelsz/go-crud-api/internal/ports/in/dto"
	"github.com/henriquelsz/go-crud-api/internal/usecases"
)

type SongController struct {
	service in.SongService
}

func NewSongController(service in.SongService) *SongController {
	return &SongController{
		service: service,
	}
}

func NewSongContoller(service in.SongService) *SongController {
	return NewSongController(service)
}

func (c *SongController) CreateSong(ctx *gin.Context) {
	var input dto.CreateSongInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	song, err := c.service.CreateSong(ctx.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, usecases.ErrInvalidInput),
			errors.Is(err, usecases.ErrInvalidSongTitle),
			errors.Is(err, usecases.ErrInvalidSongArtist):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		case errors.Is(err, usecases.ErrConflict):
			ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
	}

	ctx.JSON(http.StatusCreated, song)
}

func (c *SongController) GetSongByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	song, err := c.service.GetSongByID(ctx.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, usecases.ErrNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
	}

	ctx.JSON(http.StatusOK, song)
}

func (c *SongController) ListSongs(ctx *gin.Context) {
	songs, err := c.service.ListSongs(ctx.Request.Context(), domain.SongFilter{})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, songs)
}

func (c *SongController) DeleteSong(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	err = c.service.DeleteSong(ctx.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, usecases.ErrNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
	}

	ctx.Status(http.StatusNoContent)
}

func (c *SongController) SearchSongs(ctx *gin.Context) {
	filter := domain.SongFilter{
		Query: ctx.Query("query"),
	}

	songs, err := c.service.SearchSongs(ctx.Request.Context(), filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, songs)
}
