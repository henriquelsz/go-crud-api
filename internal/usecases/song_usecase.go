package usecases

import "github.com/henriquelsz/go-crud-api/internal/domain"
import "github.com/henriquelsz/go-crud-api/internal/ports/in"
import "github.com/henriquelsz/go-crud-api/internal/ports/out"
import "github.com/henriquelsz/go-crud-api/internal/ports/in/dto"

import "context"
import "errors"
import "time"

var (
	ErrInvalidSongTitle = errors.New("Song title is required")
	ErrInvalidSongArtist = errors.New("Song artist is required")
	ErrInvalidInput = errors.New("Invalid input")
	ErrNotFound = errors.New("Song not found")
	ErrConflict = errors.New("Conflict")
)

type songUsecase struct {
	songRepository out.SongRepository
}

var _ in.SongService = (*songUsecase)(nil)

func NewSongUsecase(repo out.SongRepository) in.SongService {
	return &songUsecase{
		songRepository: repo,
	}
}

func (u *songUsecase) CreateSong(ctx context.Context, input dto.CreateSongInput) (*domain.Song, error) {
	if input.Title == "" {
		return nil, ErrInvalidSongTitle
	}
	if input.Artist == "" {
		return nil, ErrInvalidSongArtist
	}

	now := time.Now()

	song := &domain.Song{
		Title: input.Title,
		Artist: input.Artist,
		Album: input.Album,
		Year: input.Year,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := u.songRepository.CreateSong(song); err != nil {
		return nil, err
	}

	return song, nil
}

func (u *songUsecase) GetSongByID(ctx context.Context, id int64) (*domain.Song, error) {
	return u.songRepository.GetSongByID(id)
}

func (u *songUsecase) ListSongs(ctx context.Context, filter domain.SongFilter) ([]*domain.Song, error) {

	if filter.Query != "" {
		return u.songRepository.List()
	}
	
	return u.songRepository.Search(filter)
}

func (u *songUsecase) DeleteSong(ctx context.Context, id int64) error {
	return u.songRepository.Delete(id)
}

func (u *songUsecase) SearchSongs(ctx context.Context, filter domain.SongFilter) ([]*domain.Song, error) {
	return u.songRepository.Search(filter)
}