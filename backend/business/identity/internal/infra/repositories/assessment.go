package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"seven/identity/internal/domain"
)

func scanAssessment(row *sql.Row) (domain.Assessment, error) {
	var result domain.Assessment
	var raw []byte
	err := row.Scan(&result.CompletedAt, &raw)
	if err == sql.ErrNoRows {
		return result, domain.Unauthorized
	}
	if err != nil {
		return result, err
	}
	result.Answers = []domain.Answer{}
	if raw != nil {
		err = json.Unmarshal(raw, &result.Answers)
	}
	return result, err
}

func (s Store) Assessment(ctx context.Context, hash []byte) (domain.Assessment, error) {
	return scanAssessment(s.DB.QueryRowContext(ctx, `
 SELECT completed_at,answers FROM sessions LEFT JOIN assessments USING(account_id)
 WHERE token_hash=$1 AND expires_at>now()`, hash))
}

func (s Store) SaveAssessment(ctx context.Context, hash []byte, answers []domain.Answer) (domain.Assessment, error) {
	raw, err := json.Marshal(answers)
	if err != nil {
		return domain.Assessment{}, err
	}
	return scanAssessment(s.DB.QueryRowContext(ctx, `
 INSERT INTO assessments(account_id,completed_at,answers)
 SELECT account_id,now(),$2::jsonb FROM sessions WHERE token_hash=$1 AND expires_at>now()
 ON CONFLICT(account_id) DO UPDATE SET completed_at=excluded.completed_at,answers=excluded.answers
 RETURNING completed_at,answers`, hash, string(raw)))
}

func (s Store) DismissAssessment(ctx context.Context, hash []byte) error {
	var id int64
	err := s.DB.QueryRowContext(ctx, `
 WITH owner AS (SELECT account_id FROM sessions WHERE token_hash=$1 AND expires_at>now()),
 dismissed AS (INSERT INTO assessments(account_id) SELECT account_id FROM owner ON CONFLICT DO NOTHING)
 SELECT account_id FROM owner`, hash).Scan(&id)
	if err == sql.ErrNoRows {
		return domain.Unauthorized
	}
	return err
}
