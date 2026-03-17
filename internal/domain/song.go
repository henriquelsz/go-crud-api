package domain

import "time"

type Song struct {
	ID        int64
	Title     string
	Artist    string
	Album     string
	Year      int64
	CreatedAt time.Time
	UpdatedAt time.Time
}
	
