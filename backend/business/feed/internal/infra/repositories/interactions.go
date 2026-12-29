package repositories

import (
	"context"
	"database/sql"
	"seven/feed/internal/domain"
)

const actorVisible = `NOT a.suspended AND NOT EXISTS(SELECT FROM social_blocks b WHERE (b.owner,b.target) IN (($1,a.account_id),(a.account_id,$1)))`
const commentVisible = actorVisible + ` AND NOT c.hidden AND NOT EXISTS(SELECT FROM feed_cases d WHERE d.kind='comment' AND d.target=c.id::text AND d.reporter=$1)
 AND (c.parent IS NULL OR EXISTS(SELECT FROM feed_comments parent JOIN social_profiles a ON a.feed_ref=parent.actor WHERE parent.id=c.parent AND NOT parent.hidden AND ` + actorVisible + ` AND NOT EXISTS(SELECT FROM feed_cases d WHERE d.kind='comment' AND d.target=parent.id::text AND d.reporter=$1)))`

func (s Store) Thread(ctx context.Context, v domain.Viewer, id int64) ([]domain.Comment, error) {
	rows, err := s.DB.QueryContext(ctx, `WITH allowed AS (SELECT f.id`+visible+` AND f.id=$2)
 SELECT c.id,coalesce(c.parent,0),a.handle,a.card->>'name',c.body,a.account_id=$1,c.created_at FROM feed_comments c JOIN allowed ON allowed.id=c.post_id JOIN social_profiles a ON a.feed_ref=c.actor
 WHERE `+commentVisible+` ORDER BY coalesce(c.parent,c.id),c.id`, v.Account, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.Comment{}
	for rows.Next() {
		var c domain.Comment
		if err = rows.Scan(&c.ID, &c.Parent, &c.Handle, &c.Name, &c.Text, &c.Mine, &c.Created); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

func (s Store) Interact(ctx context.Context, v domain.Viewer, i domain.Interaction) error {
	const allowed = `WITH allowed AS (SELECT f.id` + visible + ` AND f.id=$2) `
	args := []any{v.Account, i.ID, v.Ref}
	var q string
	switch i.Action {
	case "react":
		if i.Text == "" {
			q = "DELETE FROM feed_reactions WHERE post_id IN (SELECT id FROM allowed) AND actor=$3"
		} else {
			q = `INSERT INTO feed_reactions(post_id,actor,kind) SELECT id,$3,$4 FROM allowed ON CONFLICT(post_id,actor) DO UPDATE SET kind=excluded.kind,created_at=now()`
			args = append(args, i.Text)
		}
	case "save":
		q = "INSERT INTO feed_bookmarks(post_id,actor) SELECT id,$3 FROM allowed ON CONFLICT(actor,post_id) DO UPDATE SET actor=excluded.actor"
	case "unsave":
		q = "DELETE FROM feed_bookmarks WHERE post_id IN (SELECT id FROM allowed) AND actor=$3"
	case "comment":
		q = `INSERT INTO feed_comments(post_id,actor,body,parent) SELECT allowed.id,$3,$4,nullif($5::bigint,0) FROM allowed
 WHERE $5=0 OR EXISTS(SELECT FROM feed_comments c JOIN social_profiles a ON a.feed_ref=c.actor WHERE c.id=$5 AND c.post_id=allowed.id AND c.parent IS NULL AND ` + commentVisible + `)`
		args = append(args, i.Text, i.Parent)
	case "edit":
		q = "UPDATE feed_comments SET body=$5 WHERE post_id IN (SELECT id FROM allowed) AND actor=$3 AND id=$4 AND NOT hidden"
		args = append(args, i.Comment, i.Text)
	case "delete":
		q = "DELETE FROM feed_comments WHERE post_id IN (SELECT id FROM allowed) AND actor=$3 AND id=$4"
		args = append(args, i.Comment)
	default:
		return domain.Invalid
	}
	return changed(s.DB.ExecContext(ctx, allowed+q, args...))
}

func (s Store) Invite(ctx context.Context, v domain.Viewer, invite, handle string) error {
	return changed(s.DB.ExecContext(ctx, `INSERT INTO feed_invites(invite,sender,recipient)
 SELECT e.invite,p.feed_ref,a.feed_ref FROM campaigns e JOIN campaign_hosts h ON h.id=e.host_id
 JOIN social_profiles p ON p.account_id=h.account_id JOIN social_follows r ON r.target=h.account_id AND r.accepted
 JOIN social_profiles a ON a.account_id=r.follower
 WHERE h.account_id=$1 AND e.invite=$2 AND a.handle=$3 AND (now() AT TIME ZONE e.zone)::date<e.starts_on
 AND NOT p.suspended AND `+actorVisible+` ON CONFLICT DO NOTHING`, v.Account, invite, handle))
}

func (s Store) Preferences(ctx context.Context, v domain.Viewer, p domain.Preferences) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO feed_preferences(account_id,requests,interactions,invites) VALUES($1,$2,$3,$4)
 ON CONFLICT(account_id) DO UPDATE SET requests=$2,interactions=$3,invites=$4`, v.Account, p.Requests, p.Interactions, p.Invites)
	return err
}
func (s Store) Read(ctx context.Context, v domain.Viewer) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO feed_preferences(account_id,read_at) VALUES($1,now()) ON CONFLICT(account_id) DO UPDATE SET read_at=now()", v.Account)
	return err
}

func (s Store) Inbox(ctx context.Context, v domain.Viewer) (domain.Inbox, error) {
	result := domain.Inbox{Items: []domain.Alert{}, Preferences: domain.Preferences{Requests: true, Interactions: true, Invites: true}}
	p := &result.Preferences
	err := s.DB.QueryRowContext(ctx, "SELECT requests,interactions,invites FROM feed_preferences WHERE account_id=$1", v.Account).Scan(&p.Requests, &p.Interactions, &p.Invites)
	if err != nil && err != sql.ErrNoRows {
		return result, err
	}
	if v.Ref == "" {
		return result, nil
	}
	// Derive alerts from live rows so revoked access, deleted replies and
	// cancelled invitations disappear without a separate notification copy.
	rows, err := s.DB.QueryContext(ctx, `WITH allowed AS (SELECT f.id,p.account_id`+visible+`),
 alerts AS (
 SELECT 'request' AS kind,a.handle,0::bigint AS post,'' AS invite,r.requested_at AS stamp
 FROM social_follows r JOIN social_profiles a ON a.account_id=r.follower
 WHERE $2 AND r.target=$1 AND NOT r.accepted AND `+actorVisible+`
 UNION ALL
 SELECT x.kind,a.handle,f.id,'',x.created_at FROM feed_reactions x JOIN allowed f ON f.id=x.post_id JOIN social_profiles a ON a.feed_ref=x.actor
 WHERE $3 AND f.account_id=$1 AND a.account_id<>$1 AND `+actorVisible+`
 UNION ALL
 SELECT CASE WHEN parent.actor=$5 THEN 'reply' ELSE 'comment' END,a.handle,f.id,'',c.created_at
 FROM feed_comments c JOIN allowed f ON f.id=c.post_id JOIN social_profiles a ON a.feed_ref=c.actor
 LEFT JOIN feed_comments parent ON parent.id=c.parent
 WHERE $3 AND (f.account_id=$1 OR parent.actor=$5) AND a.account_id<>$1 AND `+commentVisible+`
 UNION ALL
 SELECT 'invite',a.handle,0,e.invite,i.created_at FROM feed_invites i JOIN social_profiles a ON a.feed_ref=i.sender
 JOIN campaigns e ON e.invite=i.invite JOIN campaign_hosts h ON h.id=e.host_id AND h.account_id=a.account_id
 JOIN social_follows r ON r.target=a.account_id AND r.follower=$1 AND r.accepted
 WHERE $4 AND i.recipient=$5 AND (now() AT TIME ZONE e.zone)::date<e.starts_on AND `+actorVisible+`
 ) SELECT kind,handle,post,invite,stamp,stamp>coalesce((SELECT read_at FROM feed_preferences WHERE account_id=$1),'-infinity') FROM alerts ORDER BY stamp DESC LIMIT 100`, v.Account, p.Requests, p.Interactions, p.Invites, v.Ref)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var item domain.Alert
		if err = rows.Scan(&item.Kind, &item.Actor, &item.Post, &item.Invite, &item.Created, &item.Unread); err != nil {
			return result, err
		}
		result.Items = append(result.Items, item)
	}
	return result, rows.Err()
}
