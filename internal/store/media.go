package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/DragonSecurity/dragonprincess/internal/content"
)

// PutMedia stores bytes addressed by their sha256. Uploading the same file
// twice returns the existing row, with the new alt text and file name.
// filename is the cleaned download name for documents, empty for images.
func (s *Store) PutMedia(ctx context.Context, contentType, alt, filename string, data []byte) (content.Media, error) {
	sum := sha256.Sum256(data)
	id := hex.EncodeToString(sum[:])
	_, err := s.db.ExecContext(ctx, `INSERT INTO media (id, content_type, size, alt, filename, data, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET alt = excluded.alt, filename = excluded.filename`,
		id, contentType, len(data), alt, filename, data, fmtTime(s.now()))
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
	cols := "id, content_type, filename, size, alt, created_at, NULL"
	if withData {
		cols = "id, content_type, filename, size, alt, created_at, data"
	}
	err := s.db.QueryRowContext(ctx, `SELECT `+cols+` FROM media WHERE id = ?`, id).
		Scan(&m.ID, &m.ContentType, &m.Filename, &m.Size, &m.Alt, &cr, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return m, nil, ErrNotFound
	}
	m.CreatedAt = parseTime(cr)
	return m, data, err
}

func (s *Store) ListMedia(ctx context.Context) ([]content.Media, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, content_type, filename, size, alt, created_at FROM media ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r interface{ Scan(...any) error }) (content.Media, error) {
		var m content.Media
		var cr string
		err := r.Scan(&m.ID, &m.ContentType, &m.Filename, &m.Size, &m.Alt, &cr)
		m.CreatedAt = parseTime(cr)
		return m, err
	})
}

// ErrNotImage is returned when a cover or avatar points at a document.
var ErrNotImage = errors.New("a cover or avatar must be an image, not a document")

// requireImage checks that an optional cover or avatar reference names an
// image. A missing row is left to the foreign key, which reports it.
func (s *Store) requireImage(ctx context.Context, id *string) error {
	if id == nil {
		return nil
	}
	var ct string
	err := s.db.QueryRowContext(ctx, `SELECT content_type FROM media WHERE id = ?`, *id).Scan(&ct)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !strings.HasPrefix(ct, "image/") {
		return ErrNotImage
	}
	return nil
}

// DeleteMedia removes a file; cover and avatar references to it are cleared
// (ON DELETE SET NULL). Links to it in markdown are not, and will 404.
func (s *Store) DeleteMedia(ctx context.Context, id string) error {
	return s.deleteByID(ctx, "media", id)
}
