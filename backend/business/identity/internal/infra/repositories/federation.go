package repositories

import (
	"context"
	"database/sql"
	"seven/identity/internal/domain"
)

func (s Store) Begin(ctx context.Context, key []byte, a domain.Authorization) error {
	_, err := s.DB.ExecContext(ctx, `WITH expired AS (DELETE FROM oidc_flows WHERE expires_at<=now())
 INSERT INTO oidc_flows(browser,state,nonce,verifier,expires_at) VALUES($1,$2,$3,$4,now()+interval '10 minutes')`, key, a.State, a.Nonce, a.Verifier)
	return err
}
func (s Store) Consume(ctx context.Context, key []byte, state string) (domain.Authorization, error) {
	var a domain.Authorization
	err := s.DB.QueryRowContext(ctx, `DELETE FROM oidc_flows WHERE browser=$1 AND state=$2 AND expires_at>now() RETURNING state,nonce,verifier`, key, state).Scan(&a.State, &a.Nonce, &a.Verifier)
	if err == sql.ErrNoRows {
		err = domain.Unauthorized
	}
	return a, err
}

// Email is contact information. Only issuer and subject identify the account.
func (s Store) Resolve(ctx context.Context, id domain.Identity) (int64, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", id.Subject); err != nil {
		return 0, err
	}
	var owner int64
	err = tx.QueryRowContext(ctx, "SELECT account_id FROM external_identities WHERE issuer=$1 AND subject=$2", id.Issuer, id.Subject).Scan(&owner)
	switch err {
	case sql.ErrNoRows:
		err = tx.QueryRowContext(ctx, "INSERT INTO accounts(email) VALUES($1) RETURNING id", id.Email).Scan(&owner)
		if err == nil {
			_, err = tx.ExecContext(ctx, "INSERT INTO external_identities(issuer,subject,account_id) VALUES($1,$2,$3)", id.Issuer, id.Subject, owner)
		}
	case nil:
		_, err = tx.ExecContext(ctx, "UPDATE accounts SET email=$1 WHERE id=$2 AND email<>$1", id.Email, owner)
	}
	if err != nil {
		return 0, err
	}
	return owner, tx.Commit()
}
