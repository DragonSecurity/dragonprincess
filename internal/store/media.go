package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"

	"github.com/DragonSecurity/dragonprincess/internal/content"
)

// PutMedia stores bytes addressed by their sha256. Uploading the same image
// twice returns the existing row.
func (s *Store) PutMedia(ctx context.Context, contentType, alt string, data []byte) (content.Media, error) {
	sum := sha256.Sum256(data)
	id := hex.EncodeToString(sum[:])
	_, err := s.db.ExecContext(ctx, `INSERT INTO media (id, content_type, size, alt, data, created_at)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT (id) DO UPDATE SET alt = excluded.alt`,
		id, contentType, len(data), alt, data, fmtTime(s.now()))
	if err != nil {
		return content.Media{}, err
	}
	m, _, err := s.getMedia(ctx, id, false)
	return m, err
}

// GetMedia returns metadata and bytes for serving.
func (s *Store) GetMedia(ctx context.Context, id string) (content.Media, []byte, error) {
	return s.getMedia(ctx, id, true)
}

func (s *Store) getMedia(ctx context.Context, id string, withData bool) (content.Media, []byte, error) {
	var (
		m    content.Media
		data []byte
		cr   string
	)
	cols := "id, content_type, size, alt, created_at, NULL"
	if withData {
		cols = "id, content_type, size, alt, created_at, data"
	}
	err := s.db.QueryRowContext(ctx, `SELECT `+cols+` FROM media WHERE id = ?`, id).
		Scan(&m.ID, &m.ContentType, &m.Size, &m.Alt, &cr, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return m, nil, ErrNotFound
	}
	m.CreatedAt = parseTime(cr)
	return m, data, err
}

func (s *Store) ListMedia(ctx context.Context) ([]content.Media, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, content_type, size, alt, created_at FROM media ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r interface{ Scan(...any) error }) (content.Media, error) {
		var m content.Media
		var cr string
		err := r.Scan(&m.ID, &m.ContentType, &m.Size, &m.Alt, &cr)
		m.CreatedAt = parseTime(cr)
		return m, err
	})
}

// DeleteMedia removes an image; references to it are cleared (ON DELETE SET NULL).
func (s *Store) DeleteMedia(ctx context.Context, id string) error {
	return s.deleteByID(ctx, "media", id)
}
