package repositories

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"seven/feed/internal/domain"
)

type Store struct{ DB *sql.DB }

func (s Store) Viewer(ctx context.Context, token string) (domain.Viewer, error) {
	var v domain.Viewer
	hash := sha256.Sum256([]byte(token))
	err := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM feed_moderators WHERE account_id=s.account_id),s.account_id,coalesce(p.feed_ref::text,''),coalesce(p.card->>'public'='true',false)
 FROM sessions s LEFT JOIN social_profiles p ON p.account_id=s.account_id AND NOT p.suspended
 WHERE s.token_hash=$1 AND s.expires_at>now()`, hash[:]).Scan(&v.Moderator, &v.Account, &v.Ref, &v.Public)
	if err == sql.ErrNoRows {
		err = domain.Unauthorized
	}
	return v, err
}

// Every read, including a direct photo request, checks current access.
const visible = ` FROM feed_posts f JOIN social_profiles p ON p.feed_ref=f.author
 LEFT JOIN social_follows r ON r.follower=$1 AND r.target=p.account_id AND r.accepted
 WHERE f.state='live' AND NOT p.suspended
 AND (p.account_id=$1 OR r.target IS NOT NULL OR (p.card->>'public'='true' AND f.audience='public'))
 AND NOT EXISTS(SELECT FROM social_blocks WHERE (owner,target) IN (($1,p.account_id),(p.account_id,$1)))
 AND NOT EXISTS(SELECT FROM feed_reports WHERE post_id=f.id AND reporter=$1)`

func (s Store) List(ctx context.Context, v domain.Viewer, q domain.Query) (domain.Page, error) {
	const size = 10
	page := domain.Page{Moderator: v.Moderator, Posts: []domain.Post{}, Profile: v.Ref != "", Public: v.Public}
	rows, err := s.DB.QueryContext(ctx, `SELECT f.id,p.card->>'name',p.handle,f.body,f.event,f.audience,f.photo_key IS NOT NULL,p.account_id=$1,f.created_at,
 coalesce((SELECT kind FROM feed_reactions WHERE post_id=f.id AND actor=$5::uuid),''),
 (SELECT count(*) FROM feed_reactions x JOIN social_profiles a ON a.feed_ref=x.actor WHERE x.post_id=f.id AND `+actorVisible+`),
 (SELECT count(*) FROM feed_comments c JOIN social_profiles a ON a.feed_ref=c.actor WHERE c.post_id=f.id AND `+commentVisible+`),
 EXISTS(SELECT FROM feed_bookmarks WHERE post_id=f.id AND actor=$5::uuid)`+visible+`
 AND ($2::bigint=0 OR f.id<$2)
 AND CASE WHEN $6::bigint>0 THEN f.id=$6
 WHEN $7::boolean THEN EXISTS(SELECT FROM feed_bookmarks WHERE post_id=f.id AND actor=$5::uuid)
 WHEN $3='' THEN p.account_id=$1 OR r.target IS NOT NULL ELSE p.handle=$3 END
 ORDER BY f.id DESC LIMIT $4`, v.Account, q.Before, q.Handle, size+1, sql.NullString{String: v.Ref, Valid: v.Ref != ""}, q.Post, q.Saved)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(page.Posts) == size {
			page.Next = page.Posts[size-1].ID
			break
		}
		var p domain.Post
		if err = rows.Scan(&p.ID, &p.Name, &p.Handle, &p.Text, &p.Event, &p.Audience, &p.Photo, &p.Mine, &p.Created, &p.Reaction, &p.Reactions, &p.Comments, &p.Saved); err != nil {
			return page, err
		}
		page.Posts = append(page.Posts, p)
	}
	return page, rows.Err()
}
func (s Store) Photo(ctx context.Context, v domain.Viewer, id int64) (string, error) {
	var key string
	err := s.DB.QueryRowContext(ctx, "SELECT f.photo_key"+visible+" AND f.id=$2 AND f.photo_key IS NOT NULL", v.Account, id).Scan(&key)
	if err == sql.ErrNoRows {
		err = domain.Missing
	}
	return key, err
}
func (s Store) Insert(ctx context.Context, v domain.Viewer, d domain.Draft, event, key string) (int64, error) {
	var id int64
	err := s.DB.QueryRowContext(ctx, `INSERT INTO feed_posts(author,body,audience,event,photo_key,state)
 SELECT feed_ref,$2,$3,$4,NULLIF($5,''),CASE WHEN $5='' THEN 'live' ELSE 'upload' END
 FROM social_profiles WHERE feed_ref=$1 AND NOT suspended AND ($3='followers' OR card->>'public'='true') RETURNING id`, v.Ref, d.Text, d.Audience, event, key).Scan(&id)
	if err == sql.ErrNoRows {
		err = domain.Forbidden
	}
	return id, err
}
func changed(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err == nil && n == 0 {
		return domain.Missing
	}
	return err
}
func (s Store) Finish(ctx context.Context, id int64) error {
	return changed(s.DB.ExecContext(ctx, "UPDATE feed_posts SET state='live' WHERE id=$1 AND state='upload'", id))
}
func (s Store) Edit(ctx context.Context, v domain.Viewer, id int64, d domain.Draft) error {
	return changed(s.DB.ExecContext(ctx, `UPDATE feed_posts f SET body=$3,audience=$4 FROM social_profiles p
 WHERE f.id=$1 AND f.author=p.feed_ref AND p.feed_ref=$2 AND f.state='live'
 AND ($4='followers' OR p.card->>'public'='true') AND ($3<>'' OR f.event<>'' OR f.photo_key IS NOT NULL)`, id, v.Ref, d.Text, d.Audience))
}
func (s Store) Report(ctx context.Context, v domain.Viewer, id int64) error {
	return s.Flag(ctx, v, domain.Flag{Kind: "post", ID: id, Reason: "Conteúdo inadequado"})
}
func (s Store) Remove(ctx context.Context, v domain.Viewer, id int64) error {
	return changed(s.DB.ExecContext(ctx, "UPDATE feed_posts SET state='removed' WHERE id=$1 AND author=$2 AND state IN ('live','hidden')", id, v.Ref))
}

// Leave tombstones until storage confirms deletion. An interrupted upload
// is never visible, and becomes eligible for cleanup after one hour.
func (s Store) Cleanup(ctx context.Context, remove func(context.Context, string) error) error {
	rows, err := s.DB.QueryContext(ctx, `UPDATE feed_posts SET state='removed' WHERE id IN (
 SELECT id FROM feed_posts f WHERE state='removed' OR
 (state='upload' AND created_at<now()-interval '1 hour') OR
 (state IN ('live','hidden') AND NOT EXISTS(SELECT FROM social_profiles WHERE feed_ref=f.author))
 ORDER BY id LIMIT 100) RETURNING id,coalesce(photo_key,'')`)
	if err != nil {
		return err
	}
	defer rows.Close()
	keys := map[int64]string{}
	for rows.Next() {
		var id int64
		var key string
		if err = rows.Scan(&id, &key); err != nil {
			return err
		}
		keys[id] = key
	}
	if err = rows.Err(); err != nil {
		return err
	}
	var failure error
	for id, key := range keys {
		if key != "" {
			if err = remove(ctx, key); err != nil {
				failure = err
				continue
			}
		}
		if _, err = s.DB.ExecContext(ctx, "DELETE FROM feed_posts WHERE id=$1 AND state='removed'", id); err != nil {
			return err
		}
	}
	return failure
}
