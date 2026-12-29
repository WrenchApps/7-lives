package repositories

import (
	"context"
	"database/sql"
	"seven/identity/internal/domain"
)

type sessionReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func socialOwner(ctx context.Context, db sessionReader, hash []byte) (int64, error) {
	var owner int64
	var profile bool
	err := db.QueryRowContext(ctx, `SELECT s.account_id,p.account_id IS NOT NULL FROM sessions s
 LEFT JOIN social_profiles p ON s.account_id=p.account_id
 WHERE s.token_hash=$1 AND s.expires_at>now()`, hash).Scan(&owner, &profile)
	if err == sql.ErrNoRows {
		return 0, domain.Unauthorized
	}
	if err == nil && !profile {
		return 0, domain.Unavailable
	}
	return owner, err
}

func (s Store) Contacts(ctx context.Context, hash []byte, list, query string) ([]domain.Contact, error) {
	owner, err := socialOwner(ctx, s.DB, hash)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT p.handle,p.card->>'name',coalesce(p.card->>'public'='true',false),
 outgoing.accepted IS TRUE,outgoing.accepted IS FALSE
 FROM social_profiles p
 LEFT JOIN social_follows outgoing ON outgoing.follower=$1 AND outgoing.target=p.account_id
 LEFT JOIN social_follows incoming ON incoming.target=$1 AND incoming.follower=p.account_id
 LEFT JOIN social_blocks mine ON mine.owner=$1 AND mine.target=p.account_id
 LEFT JOIN social_blocks theirs ON theirs.target=$1 AND theirs.owner=p.account_id
 WHERE p.account_id<>$1 AND (NOT p.suspended OR $2='blocked') AND CASE
 WHEN $2='blocked' THEN mine.target IS NOT NULL
 WHEN mine.target IS NOT NULL OR theirs.target IS NOT NULL THEN false
 WHEN $2='followers' THEN incoming.accepted IS TRUE
 WHEN $2='incoming' THEN incoming.accepted IS FALSE
 WHEN $2='following' THEN outgoing.accepted IS TRUE
 WHEN $2='sent' THEN outgoing.accepted IS FALSE
 WHEN $2='search' THEN
   (p.card->>'public'='true' AND (strpos(p.handle,$3)>0 OR strpos(lower(p.card->>'name'),$3)>0))
   OR (p.card->>'requests'='true' AND p.handle=$3)
 ELSE false END
 ORDER BY (p.handle=$3) DESC,p.handle LIMIT CASE WHEN $2='search' THEN 30 END`, owner, list, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	contacts := []domain.Contact{}
	for rows.Next() {
		var c domain.Contact
		if err = rows.Scan(&c.Handle, &c.Name, &c.Public, &c.Following, &c.Pending); err != nil {
			return nil, err
		}
		contacts = append(contacts, c)
	}
	return contacts, rows.Err()
}

func (s Store) ChangeContact(ctx context.Context, hash []byte, action, handle string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	me, err := socialOwner(ctx, tx, hash)
	if err != nil {
		return err
	}
	// Serialize both directions, including concurrent changes of visibility.
	rows, err := tx.QueryContext(ctx, `SELECT account_id,coalesce(card->>'public'='true',false),coalesce(card->>'requests'='true',false)
 FROM social_profiles WHERE (account_id=$1 OR handle=$2) AND (NOT suspended OR $3 IN ('unblock','unfollow','remove','decline')) ORDER BY account_id FOR UPDATE`, me, handle, action)
	if err != nil {
		return err
	}
	defer rows.Close()
	var other int64
	var public, requests, found bool
	for rows.Next() {
		var id int64
		var visible, optIn bool
		if err = rows.Scan(&id, &visible, &optIn); err != nil {
			return err
		}
		if id == me {
			found = true
		} else {
			other, public, requests = id, visible, optIn
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if !found || other == 0 {
		return domain.Unavailable
	}
	var blocked, related bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM social_blocks WHERE (owner,target) IN (($1,$2),($2,$1))),
 EXISTS(SELECT FROM social_follows WHERE (follower,target) IN (($1,$2),($2,$1)))`, me, other).Scan(&blocked, &related)
	if err != nil {
		return err
	}
	if blocked && action != "unblock" {
		return domain.Unavailable
	}
	var statement string
	switch action {
	case "follow":
		if !public && !requests {
			return domain.Unavailable
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO social_follows(follower,target,accepted) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", me, other, public)
	case "unfollow":
		statement = "DELETE FROM social_follows WHERE follower=$1 AND target=$2"
	case "accept":
		statement = "UPDATE social_follows SET accepted=true WHERE follower=$2 AND target=$1 AND NOT accepted"
	case "decline":
		statement = "DELETE FROM social_follows WHERE follower=$2 AND target=$1 AND NOT accepted"
	case "remove":
		statement = "DELETE FROM social_follows WHERE follower=$2 AND target=$1 AND accepted"
	case "block":
		if !public && !requests && !related {
			return domain.Unavailable
		}
		statement = `WITH removed AS (DELETE FROM social_follows WHERE (follower,target) IN (($1,$2),($2,$1)))
 INSERT INTO social_blocks(owner,target) VALUES($1,$2)`
	case "unblock":
		statement = "DELETE FROM social_blocks WHERE owner=$1 AND target=$2"
	default:
		return domain.Invalid
	}
	if statement != "" {
		result, e := tx.ExecContext(ctx, statement, me, other)
		if e != nil {
			return e
		}
		n, e := result.RowsAffected()
		if e != nil {
			return e
		}
		if n == 0 {
			return domain.Unavailable
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}
