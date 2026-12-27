package repositories

import (
	"context"
	"github.com/lib/pq"
	"seven/habits/internal/domain"
)

// Only dates with a record can earn XP. Include planned habits without a
// record on those dates so a partial day never earns the full-day bonus.
func (s Store) Activity(ctx context.Context, owner int64, date string) (domain.Activity, error) {
	var a domain.Activity
	rows, err := s.DB.QueryContext(ctx, `WITH dates AS (
 SELECT DISTINCT r.recorded_on AS day FROM habits h
 JOIN habit_totals r ON r.habit_id=h.id
 WHERE h.account_id=$1 AND r.recorded_on<=$2::date
 )
 SELECT d.day,count(*),array_agg(h.pillar) FILTER (WHERE r.total>=t.target)
 FROM dates d JOIN habits h ON h.account_id=$1 AND (h.archived_from IS NULL OR h.archived_from>d.day)
 JOIN LATERAL (SELECT target FROM habit_targets WHERE habit_id=h.id AND starts_on<=d.day ORDER BY starts_on DESC LIMIT 1) t ON true
 LEFT JOIN habit_totals r ON r.habit_id=h.id AND r.recorded_on=d.day
 GROUP BY d.day ORDER BY d.day`, owner, date)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var day domain.ActivityDay
		if err = rows.Scan(&day.Date, &day.Planned, pq.Array(&day.Pillars)); err != nil {
			return a, err
		}
		a.Days = append(a.Days, day)
	}
	if err = rows.Err(); err != nil {
		return a, err
	}
	// Use the same daily score as both challenge dashboards. Never read assessment answers.
	err = s.DB.QueryRowContext(ctx, `SELECT
 EXISTS(SELECT 1 FROM assessments WHERE account_id=$1 AND completed_at IS NOT NULL),
 (SELECT count(*) FROM challenge_entries e JOIN habits h ON h.id=e.habit_id
 WHERE h.account_id=$1 AND e.withdrawn_score IS NULL AND e.ends_on<$2::date
 AND `+score+`=e.ends_on-e.starts_on+1),
 (SELECT count(*) FROM campaign_members m JOIN campaigns e ON e.invite=m.invite
 JOIN habits h ON h.id=m.habit_id
 WHERE m.account_id=$1 AND h.account_id=$1 AND m.withdrawn_score IS NULL AND e.ends_on<$2::date
 AND `+score+`=e.ends_on-e.starts_on+1)`, owner, date).Scan(&a.Assessed, &a.Individual, &a.Collective)
	return a, err
}
