package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/lib/pq"
	"seven/identity/internal/domain"
)

func (s Store) Social(ctx context.Context, hash []byte, handle string) (*domain.SocialCard, error) {
	var raw []byte
	err := s.DB.QueryRowContext(ctx, `SELECT p.card FROM sessions s
 LEFT JOIN social_profiles p ON
 ($2='' AND p.account_id=s.account_id) OR
 ($2<>'' AND p.handle=$2 AND NOT p.suspended
 AND (p.card->>'public'='true' OR EXISTS (
 SELECT FROM social_follows f WHERE f.follower=s.account_id AND f.target=p.account_id AND f.accepted))
 AND NOT EXISTS (SELECT FROM social_blocks b WHERE (b.owner,b.target) IN ((s.account_id,p.account_id),(p.account_id,s.account_id))))
 WHERE s.token_hash=$1 AND s.expires_at>now()`, hash, handle).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, domain.Unauthorized
	}
	if err != nil {
		return nil, err
	}
	if raw == nil {
		if handle != "" {
			return nil, domain.Unavailable
		}
		return nil, nil
	}
	var c domain.SocialCard
	if err = json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s Store) SaveSocial(ctx context.Context, hash []byte, c domain.SocialCard) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx, `INSERT INTO social_profiles(account_id,card)
 SELECT account_id,$2::jsonb FROM sessions WHERE token_hash=$1 AND expires_at>now()
 ON CONFLICT(account_id) DO UPDATE SET card=excluded.card`, hash, string(raw))
	var pg *pq.Error
	if errors.As(err, &pg) && pg.Code == "23505" {
		return domain.HandleTaken
	}
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return domain.Unauthorized
	}
	return err
}
func (s Store) RemoveSocial(ctx context.Context, hash []byte) error {
	var id int64
	err := s.DB.QueryRowContext(ctx, `WITH owner AS
 (SELECT account_id FROM sessions WHERE token_hash=$1 AND expires_at>now()),
 deleted AS (DELETE FROM social_profiles WHERE account_id IN (SELECT account_id FROM owner))
 SELECT account_id FROM owner`, hash).Scan(&id)
	if err == sql.ErrNoRows {
		return domain.Unauthorized
	}
	return err
}

func (s Store) HideSocial(ctx context.Context, hash []byte) error {
	var id int64
	err := s.DB.QueryRowContext(ctx, `WITH owner AS
 (SELECT account_id FROM sessions WHERE token_hash=$1 AND expires_at>now()),
 hidden AS (UPDATE social_profiles SET card=jsonb_set(card-'requests','{public}','false') WHERE account_id IN (SELECT account_id FROM owner))
 SELECT account_id FROM owner`, hash).Scan(&id)
	if err == sql.ErrNoRows {
		return domain.Unauthorized
	}
	return err
}
