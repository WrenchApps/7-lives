package repositories

import (
	"context"
	"database/sql"
	"seven/feed/internal/domain"
)

func (s Store) Flag(ctx context.Context, v domain.Viewer, d domain.Flag) error {
	switch d.Kind {
	case "post":
		return changed(s.DB.ExecContext(ctx, `WITH reported AS (INSERT INTO feed_reports(post_id,reporter)
 SELECT f.id,$1`+visible+` AND f.id=$2 AND p.account_id<>$1 ON CONFLICT DO NOTHING RETURNING post_id)
 INSERT INTO feed_cases(kind,target,reporter,reason) SELECT 'post',post_id::text,$1,$3 FROM reported ON CONFLICT DO NOTHING`, v.Account, d.ID, d.Reason))
	case "comment":
		return changed(s.DB.ExecContext(ctx, `WITH allowed AS (SELECT f.id`+visible+`)
 INSERT INTO feed_cases(kind,target,reporter,reason)
 SELECT 'comment',c.id::text,$1,$3 FROM feed_comments c JOIN allowed ON allowed.id=c.post_id JOIN social_profiles a ON a.feed_ref=c.actor
 WHERE c.id=$2 AND a.account_id<>$1 AND `+commentVisible+` ON CONFLICT DO NOTHING`, v.Account, d.ID, d.Reason))
	case "profile":
		return changed(s.DB.ExecContext(ctx, `INSERT INTO feed_cases(kind,target,reporter,reason)
 SELECT 'profile',a.feed_ref::text,$1,$3 FROM social_profiles a WHERE a.handle=$2 AND a.account_id<>$1
 AND (a.card->>'public'='true' OR EXISTS(SELECT FROM social_follows WHERE follower=$1 AND target=a.account_id AND accepted))
 AND `+actorVisible+` ON CONFLICT DO NOTHING`, v.Account, d.Handle, d.Reason))
	}
	return domain.Invalid
}

// Moderators can only inspect open reports about another account.
const pending = ` FROM feed_cases d
 LEFT JOIN feed_posts f ON d.kind='post' AND f.id::text=d.target AND f.state='live'
 LEFT JOIN feed_comments c ON d.kind='comment' AND c.id::text=d.target AND NOT c.hidden
 JOIN social_profiles a ON a.feed_ref::text=CASE d.kind WHEN 'profile' THEN d.target WHEN 'post' THEN f.author::text ELSE c.actor::text END
 WHERE d.decision IS NULL AND d.reporter<>$1 AND a.account_id<>$1 AND NOT a.suspended AND EXISTS(SELECT FROM feed_moderators WHERE account_id=$1)`

func (s Store) Queue(ctx context.Context, v domain.Viewer) ([]domain.Case, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT d.id,d.kind,a.handle,d.reason,
 CASE d.kind WHEN 'post' THEN concat_ws(' ',f.body,f.event) WHEN 'comment' THEN c.body ELSE concat_ws(' ',a.card->>'name',a.card->>'bio',a.card->>'church') END,
 f.photo_key IS NOT NULL,d.created_at,CASE WHEN d.kind='profile' THEN coalesce(a.card->>'photo','') ELSE '' END`+pending+" ORDER BY d.id LIMIT 30", v.Account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.Case{}
	for rows.Next() {
		var d domain.Case
		if err = rows.Scan(&d.ID, &d.Kind, &d.Handle, &d.Reason, &d.Text, &d.Photo, &d.Created, &d.Avatar); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}
func (s Store) Evidence(ctx context.Context, v domain.Viewer, id int64) (string, error) {
	var key string
	err := s.DB.QueryRowContext(ctx, "SELECT f.photo_key"+pending+" AND d.id=$2 AND f.photo_key IS NOT NULL", v.Account, id).Scan(&key)
	if err == sql.ErrNoRows {
		err = domain.Missing
	}
	return key, err
}
func (s Store) Review(ctx context.Context, v domain.Viewer, id int64, decision string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var kind, target string
	err = tx.QueryRowContext(ctx, "SELECT d.kind,d.target"+pending+" AND d.id=$2 FOR UPDATE OF d", v.Account, id).Scan(&kind, &target)
	if err == sql.ErrNoRows {
		return domain.Missing
	}
	if err != nil {
		return err
	}
	if decision == "hide" {
		q := map[string]string{"post": "UPDATE feed_posts SET state='hidden' WHERE id::text=$1 AND state='live'",
			"comment": "UPDATE feed_comments SET hidden=true WHERE id::text=$1 AND NOT hidden",
			"profile": "UPDATE social_profiles SET suspended=true WHERE feed_ref::text=$1 AND NOT suspended"}[kind]
		if err = changed(tx.ExecContext(ctx, q, target)); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE feed_cases SET decision=$1,reviewer=$2,reviewed_at=now() WHERE kind=$3 AND target=$4 AND decision IS NULL", decision, v.Account, kind, target); err != nil {
		return err
	}
	return tx.Commit()
}
