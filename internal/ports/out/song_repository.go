package out

import (
	"context"

	"github.com/henriquelsz/go-crud-api/internal/domain"
)

type SongRepository interface {
	CreateSong(ctx context.Context, song *domain.Song) error
	GetSongByID(ctx context.Context, id int64) (*domain.Song, error)
	List(ctx context.Context) ([]*domain.Song, error)
	Delete(ctx context.Context, id int64) error
	Search(ctx context.Context, filter domain.SongFilter) ([]*domain.Song, error)
}
