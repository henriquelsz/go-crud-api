package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/henriquelsz/go-crud-api/internal/domain"
	"github.com/henriquelsz/go-crud-api/internal/ports/out"
)

type SongRepository struct {
	db *sql.DB
}

var _ out.SongRepository = (*SongRepository)(nil)

func NewSongRepository(db *sql.DB) out.SongRepository {
	return &SongRepository{db: db}
}

func (r *SongRepository) CreateSong(ctx context.Context, song *domain.Song) error {
	const q = `
	INSERT INTO songs (title, artist, album, year)
	VALUES (?, ?, ?, ?)
	`

	res, err := r.db.ExecContext(ctx, q, song.Title, song.Artist, song.Album, song.Year)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}

	song.ID = id
	return nil
}

func (r *SongRepository) GetSongByID(ctx context.Context, id int64) (*domain.Song, error) {
	const q = `
	SELECT id, title, artist, album, year, created_at, updated_at
	FROM songs
	WHERE id = ?
	LIMIT 1
	`

	var song domain.Song
	err := r.db.QueryRowContext(ctx, q, id).Scan(&song.ID, &song.Title, &song.Artist, &song.Album, &song.Year, &song.CreatedAt, &song.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	return &song, nil
}

func (r *SongRepository) List(ctx context.Context) ([]*domain.Song, error) {
	const q = `
	SELECT id, title, artist, album, year, created_at, updated_at
	FROM songs
	ORDER BY id DESC
	`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Song
	for rows.Next() {
		var s domain.Song
		if err := rows.Scan(&s.ID, &s.Title, &s.Artist, &s.Album, &s.Year, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

func (r *SongRepository) Delete(ctx context.Context, id int64) error {
	const q = `
	DELETE FROM songs WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if aff == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *SongRepository) Search(ctx context.Context, filter domain.SongFilter) ([]*domain.Song, error) {
	q := `
	SELECT id, title, artist, album, year, created_at, updated_at
	FROM songs
	`

	args := []any{}

	if filter.Query != "" {
		q += ` WHERE title LIKE ? OR artist LIKE ? OR album LIKE ?`
		like := fmt.Sprintf("%%%s%%", filter.Query)
		args = append(args, like, like, like)
	}

	q += ` ORDER BY id DESC`

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Song
	for rows.Next() {
		var s domain.Song
		if err := rows.Scan(&s.ID, &s.Title, &s.Artist, &s.Album, &s.Year, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}
