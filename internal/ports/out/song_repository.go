package out

import "github.com/henriquelsz/go-crud-api/internal/domain"

type SongRepository interface {
	CreateSong(song *domain.Song) error
	GetSongByID(id int64) (*domain.Song, error)
	List() ([]*domain.Song, error)
	Delete(id int64) error
	Search(filter domain.SongFilter) ([]*domain.Song, error) 
}