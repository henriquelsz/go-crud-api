package in

import "github.com/henriquelsz/go-crud-api/internal/domain"
import "github.com/henriquelsz/go-crud-api/internal/ports/in/dto"
import "context"

type SongService interface {
	CreateSong(ctx context.Context, input dto.CreateSongInput) (*domain.Song, error)
	GetSongByID(ctx context.Context, id int64) (*domain.Song, error)
	ListSongs(ctx context.Context, filter domain.SongFilter) ([]*domain.Song, error)
	DeleteSong(ctx context.Context, id int64) error
	SearchSongs(ctx context.Context, filter domain.SongFilter) ([]*domain.Song, error)
}
