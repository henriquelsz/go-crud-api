package rest

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/henriquelsz/go-crud-api/internal/ports/in"
	"github.com/henriquelsz/go-crud-api/internal/ports/in/dto"
	"github.com/henriquelsz/go-crud-api/internal/domain"
)

type SongController struct {
	service in.SongService
}

func NewSongContoller(service in.SongService) *SongController {
	return &SongController{
		service: service,
	}
}

func (c *SongController) CreateSong(ctx *gin.Context) {
	var input dto.CreateSongInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	song, err := c.service.CreateSong(ctx.Request.Context(), input)
	if err != nil {
		switch err {
			case errors.Is(err, usecases.ErrInvalidInput):
				ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			case errors.Is(err, usecases.ErrConflict):
				ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
				return
			default:
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
				return
	}

	ctx.JSON(http.StatusCreated, song)
	
}