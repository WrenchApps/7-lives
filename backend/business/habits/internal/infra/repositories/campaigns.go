package repositories

import (
	"context"
	"database/sql"
	"seven/habits/internal/domain"
	"time"
)

func (s Store) Hosts(ctx context.Context, owner int64, now time.Time) ([]domain.Host, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id,church,zone,to_char($2::timestamptz AT TIME ZONE zone,'YYYY-MM-DD')
 FROM campaign_hosts WHERE account_id=$1 ORDER BY church`, owner, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.Host{}
	for rows.Next() {
		var h domain.Host
		if err = rows.Scan(&h.ID, &h.Church, &h.Zone, &h.Today); err != nil {
			return nil, err
		}
		result = append(result, h)
	}
	return result, rows.Err()
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return domain.Conflict
	}
	return err
}

func (s Store) Publish(ctx context.Context, owner int64, p domain.Publication, end, invite string, now time.Time) error {
	return changed(s.DB.ExecContext(ctx, `INSERT INTO campaigns(invite,host_id,church,zone,pillar,visibility,starts_on,ends_on)
 SELECT $3,id,church,zone,$4,$5,$6::date,$7::date FROM campaign_hosts
 WHERE account_id=$1 AND id=$2 AND $6::date>($8::timestamptz AT TIME ZONE zone)::date`, owner, p.HostID, invite, p.Pillar, p.Visibility, p.Start, end, now))
}

// The random invite is the only external identifier. Never list private
// campaigns unless the caller supplies it, hosts the campaign or has joined.
func (s Store) Campaigns(ctx context.Context, owner int64, date, invite string, now time.Time) ([]domain.Campaign, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT e.invite,e.church,e.zone,e.visibility,e.pillar,
 to_char(e.starts_on,'YYYY-MM-DD'),to_char(e.ends_on,'YYYY-MM-DD'),
 ($4::timestamptz AT TIME ZONE e.zone)::date < e.starts_on,
 CASE WHEN a.id IS NOT NULL THEN (SELECT count(*) FROM campaign_members x WHERE x.invite=e.invite AND x.withdrawn_score IS NULL) END,
 h.name,m.withdrawn_score IS NOT NULL,coalesce(m.withdrew_before_start,false),
 coalesce(m.withdrawn_score,`+score+`)
 FROM campaigns e
 LEFT JOIN campaign_hosts a ON a.id=e.host_id AND a.account_id=$1 AND a.church=e.church
 LEFT JOIN campaign_members m ON m.invite=e.invite AND m.account_id=$1
 LEFT JOIN habits h ON h.id=m.habit_id AND h.account_id=$1
 WHERE e.invite=$3 OR a.id IS NOT NULL OR m.account_id IS NOT NULL
 OR (e.visibility='PUBLIC' AND ($4::timestamptz AT TIME ZONE e.zone)::date < e.starts_on)
 ORDER BY (e.invite=$3) DESC, m.account_id IS NOT NULL DESC, e.starts_on,e.invite`, owner, date, invite, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.Campaign{}
	for rows.Next() {
		var c domain.Campaign
		var habit sql.NullString
		var withdrawn, early bool
		var total int
		if err = rows.Scan(&c.Invite, &c.Church, &c.Zone, &c.Visibility, &c.Pillar, &c.Start, &c.End, &c.Open, &c.Count, &habit, &withdrawn, &early, &total); err != nil {
			return nil, err
		}
		if habit.Valid {
			c.Resolve(date, habit.String, total, withdrawn, early)
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

func (s Store) Enroll(ctx context.Context, owner, id int64, date, invite string, now time.Time) error {
	return changed(s.DB.ExecContext(ctx, `INSERT INTO campaign_members(invite,account_id,habit_id)
 SELECT e.invite,$1,h.id FROM campaigns e JOIN habits h ON h.pillar=e.pillar
 WHERE e.invite=$2 AND h.account_id=$1 AND h.id=$3 AND h.archived_from IS NULL
 AND EXISTS(SELECT 1 FROM habit_targets t WHERE t.habit_id=h.id AND t.starts_on<=$4::date)
 AND ($5::timestamptz AT TIME ZONE e.zone)::date < e.starts_on
 ON CONFLICT (invite,account_id) DO UPDATE SET habit_id=campaign_members.habit_id
 WHERE campaign_members.withdrawn_score IS NULL`, owner, invite, id, date, now))
}

func (s Store) Leave(ctx context.Context, owner int64, date, invite string, now time.Time) error {
	return changed(s.DB.ExecContext(ctx, `UPDATE campaign_members m
 SET withdrew_before_start=($4::timestamptz AT TIME ZONE e.zone)::date < e.starts_on,
 withdrawn_score=CASE WHEN ($4::timestamptz AT TIME ZONE e.zone)::date < e.starts_on THEN 0 ELSE `+score+` END
 FROM campaigns e,habits h
 WHERE e.invite=$3 AND m.invite=e.invite AND m.account_id=$1 AND h.id=m.habit_id
 AND h.account_id=$1 AND m.withdrawn_score IS NULL AND $2::date<=e.ends_on`, owner, date, invite, now))
}
