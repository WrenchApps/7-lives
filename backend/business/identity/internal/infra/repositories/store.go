package repositories

import (
	"context"
	"database/sql"
	"seven/identity/internal/domain"
	"time"
)

type Store struct{ DB *sql.DB }

func (s Store) Start(ctx context.Context, id int64, hash []byte, end time.Time) error {
	_, err := s.DB.ExecContext(ctx, "WITH expired AS (DELETE FROM sessions WHERE expires_at<=now()) INSERT INTO sessions(account_id,token_hash,expires_at) VALUES($1,$2,$3)", id, hash, end)
	return err
}
func (s Store) Current(ctx context.Context, hash []byte) (domain.Session, error) {
	var sess domain.Session
	err := s.DB.QueryRowContext(ctx, `SELECT email,expires_at,a.account_id IS NULL
	FROM sessions s JOIN accounts ON accounts.id=s.account_id
	LEFT JOIN assessments a ON a.account_id=s.account_id
	WHERE token_hash=$1 AND expires_at>now()`, hash).Scan(&sess.Email, &sess.ExpiresAt, &sess.InviteAssessment)
	if err == sql.ErrNoRows {
		err = domain.Unauthorized
	}
	return sess, err
}
func (s Store) End(ctx context.Context, hash []byte) error {
	r, err := s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash=$1 AND expires_at>now()", hash)
	if err != nil {
		return err
	}
	if count, _ := r.RowsAffected(); count == 0 {
		return domain.Unauthorized
	}
	return nil
}
