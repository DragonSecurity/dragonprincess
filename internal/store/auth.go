package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"time"
)

// Owner is the single account that may sign in to the admin.
type Owner struct {
	Handle      []byte
	DisplayName string
}

// EnsureOwner returns the owner row, creating it with a random 64-byte
// WebAuthn user handle on first boot.
func (s *Store) EnsureOwner(ctx context.Context, displayName string) (Owner, error) {
	handle := make([]byte, 64)
	_, _ = rand.Read(handle)
	_, err := s.db.ExecContext(ctx, `INSERT INTO owner (id, handle, display_name, created_at)
		VALUES (1, ?, ?, ?) ON CONFLICT (id) DO NOTHING`, handle, displayName, fmtTime(s.now()))
	if err != nil {
		return Owner{}, err
	}
	var o Owner
	err = s.db.QueryRowContext(ctx, `SELECT handle, display_name FROM owner WHERE id = 1`).
		Scan(&o.Handle, &o.DisplayName)
	return o, err
}

// --- credentials -----------------------------------------------------------

// Passkey is a registered credential as the admin sees it.
type Passkey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Data       string     `json:"-"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

func (s *Store) ListCredentials(ctx context.Context) ([]Passkey, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, data, created_at, last_used_at FROM credentials ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(r interface{ Scan(...any) error }) (Passkey, error) {
		var c Passkey
		var cr string
		var used sql.NullString
		err := r.Scan(&c.ID, &c.Name, &c.Data, &cr, &used)
		c.CreatedAt, c.LastUsedAt = parseTime(cr), parseTimePtr(used)
		return c, err
	})
}

func (s *Store) AddCredential(ctx context.Context, id, name, data string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO credentials (id, name, data, created_at) VALUES (?, ?, ?, ?)`,
		id, name, data, fmtTime(s.now()))
	if isUnique(err) {
		return ErrConflict
	}
	return err
}

// TouchCredential records a successful login (and the authenticator's new
// sign counter, carried in data).
func (s *Store) TouchCredential(ctx context.Context, id, data string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE credentials SET data = ?, last_used_at = ? WHERE id = ?`, data, fmtTime(s.now()), id)
	return err
}

// ErrLastCredential protects against locking the owner out from the UI.
var ErrLastCredential = errors.New("cannot remove the last passkey")

func (s *Store) DeleteCredential(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM credentials`).Scan(&n); err != nil {
		return err
	}
	if n <= 1 {
		return ErrLastCredential
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM credentials WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

// ResetAuth deletes every passkey and session: the shell-access recovery path.
func (s *Store) ResetAuth(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM credentials; DELETE FROM sessions; DELETE FROM ceremonies;`)
	return err
}

// --- sessions --------------------------------------------------------------

func (s *Store) CreateSession(ctx context.Context, tokenHash, userAgent string, ttl time.Duration) error {
	now := s.now()
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions (token_hash, created_at, expires_at, user_agent)
		VALUES (?, ?, ?, ?)`, tokenHash, fmtTime(now), fmtTime(now.Add(ttl)), userAgent)
	return err
}

// SessionValid reports whether a non-expired session with this hash exists.
func (s *Store) SessionValid(ctx context.Context, tokenHash string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM sessions WHERE token_hash = ? AND expires_at > ?`,
		tokenHash, fmtTime(s.now())).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

// --- enrollment tokens -----------------------------------------------------

func (s *Store) CreateEnrollToken(ctx context.Context, tokenHash string, ttl time.Duration) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO enroll_tokens (token_hash, expires_at) VALUES (?, ?)`,
		tokenHash, fmtTime(s.now().Add(ttl)))
	return err
}

// EnrollTokenUsable reports whether the token exists, is unexpired and unused.
func (s *Store) EnrollTokenUsable(ctx context.Context, tokenHash string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM enroll_tokens
		WHERE token_hash = ? AND used_at IS NULL AND expires_at > ?`, tokenHash, fmtTime(s.now())).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// --- ceremonies ------------------------------------------------------------

// SaveCeremony stores WebAuthn session data between begin and finish.
func (s *Store) SaveCeremony(ctx context.Context, id, kind, data string, enroll *string, ttl time.Duration) error {
	now := s.now()
	// Opportunistic cleanup keeps the tables from growing without a cron job.
	_, _ = s.db.ExecContext(ctx, `DELETE FROM ceremonies WHERE expires_at <= ?;
		DELETE FROM sessions WHERE expires_at <= ?`, fmtTime(now), fmtTime(now))
	_, err := s.db.ExecContext(ctx, `INSERT INTO ceremonies (id, kind, data, enroll, expires_at)
		VALUES (?, ?, ?, ?, ?)`, id, kind, data, nullStr(enroll), fmtTime(now.Add(ttl)))
	return err
}

// TakeCeremony atomically fetches and deletes a ceremony, so each challenge
// can be answered at most once.
func (s *Store) TakeCeremony(ctx context.Context, id, kind string) (data string, enroll *string, err error) {
	var e sql.NullString
	err = s.db.QueryRowContext(ctx, `DELETE FROM ceremonies WHERE id = ? AND kind = ? AND expires_at > ?
		RETURNING data, enroll`, id, kind, fmtTime(s.now())).Scan(&data, &e)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, ErrNotFound
	}
	return data, strPtr(e), err
}

// FinishEnrollment stores the new credential and burns the enrollment token in
// one transaction; a token can only ever produce one passkey.
func (s *Store) FinishEnrollment(ctx context.Context, tokenHash, credID, name, data string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := fmtTime(s.now())
	res, err := tx.ExecContext(ctx, `UPDATE enroll_tokens SET used_at = ?
		WHERE token_hash = ? AND used_at IS NULL AND expires_at > ?`, now, tokenHash, now)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO credentials (id, name, data, created_at)
		VALUES (?, ?, ?, ?)`, credID, name, data, now); err != nil {
		if isUnique(err) {
			return ErrConflict
		}
		return err
	}
	return tx.Commit()
}
