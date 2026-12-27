package repositories

import (
	"context"
	"database/sql"
	"seven/habits/internal/domain"
)

func (s Store) Join(ctx context.Context, owner, id int64, pillar, start, end string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Serialize choices across different habits of the same owner.
	if _, err = tx.ExecContext(ctx, "SELECT id FROM accounts WHERE id=$1 FOR UPDATE", owner); err != nil {
		return err
	}
	var valid int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM habits h WHERE account_id=$1 AND id=$2 AND pillar=$3
 AND archived_from IS NULL AND EXISTS (SELECT 1 FROM habit_targets WHERE habit_id=h.id AND starts_on<=$4)
 FOR UPDATE`, owner, id, pillar, start).Scan(&valid)
	if err == sql.ErrNoRows {
		return domain.Missing
	}
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO challenge_entries(habit_id,starts_on,ends_on)
 SELECT $2::bigint,$4::date,$5::date WHERE NOT EXISTS (
 SELECT 1 FROM challenge_entries e JOIN habits h ON h.id=e.habit_id
 WHERE h.account_id=$1 AND h.pillar=$3 AND e.withdrawn_score IS NULL AND e.ends_on >= $4::date)`, owner, id, pillar, start, end)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// A total is unique per habit and date. Resolve its target as of that day.
const score = `(SELECT count(*) FROM habit_totals r
 WHERE r.habit_id=e.habit_id AND r.recorded_on BETWEEN e.starts_on AND least(e.ends_on,$2::date)
 AND (h.archived_from IS NULL OR r.recorded_on<h.archived_from)
 AND r.total >= (SELECT target FROM habit_targets t WHERE t.habit_id=r.habit_id
 AND t.starts_on<=r.recorded_on ORDER BY t.starts_on DESC LIMIT 1))`

func (s Store) Entries(ctx context.Context, owner int64, date string) ([]domain.Entry, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT e.id,h.pillar,h.name,to_char(e.starts_on,'YYYY-MM-DD'),to_char(e.ends_on,'YYYY-MM-DD'),
 e.withdrawn_score IS NOT NULL,coalesce(e.withdrawn_score,`+score+`)
 FROM challenge_entries e JOIN habits h ON h.id=e.habit_id WHERE h.account_id=$1 ORDER BY e.id DESC`, owner, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []domain.Entry{}
	for rows.Next() {
		var e domain.Entry
		var withdrawn bool
		if err = rows.Scan(&e.ID, &e.Pillar, &e.Habit, &e.Start, &e.End, &withdrawn, &e.Completed); err != nil {
			return nil, err
		}
		e.Resolve(date, withdrawn)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (s Store) Withdraw(ctx context.Context, owner, id int64, date string) error {
	result, err := s.DB.ExecContext(ctx, `UPDATE challenge_entries e SET withdrawn_score=`+score+`
 FROM habits h WHERE h.id=e.habit_id AND h.account_id=$1 AND e.id=$3
 AND e.withdrawn_score IS NULL AND $2::date BETWEEN e.starts_on AND e.ends_on`, owner, date, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return domain.Conflict
	}
	return err
}
