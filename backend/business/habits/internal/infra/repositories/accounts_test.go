package repositories_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"seven/habits/internal/domain"
	"seven/habits/internal/infra/repositories"
)

// Only remove data belonging to the test account. Local cascades remove
// targets, totals, challenges and memberships with their habits.
func cleanupAccount(t *testing.T, db *sql.DB, id int64) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Error(err)
		return
	}
	defer tx.Rollback()
	for _, q := range []string{
		"SELECT id FROM accounts WHERE id=$1 FOR UPDATE",
		"DELETE FROM habits WHERE account_id=$1",
		"DELETE FROM campaign_hosts WHERE account_id=$1",
		"DELETE FROM accounts WHERE id=$1",
	} {
		if _, err = tx.Exec(q, id); err != nil {
			t.Error(err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		t.Error(err)
	}
}

func TestAccountReferences(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires TEST_DATABASE_URL")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var external, local int
	err = db.QueryRow(`SELECT count(*) FILTER(WHERE confrelid='accounts'::regclass),
 count(*) FILTER(WHERE confrelid IN ('habits'::regclass,'campaigns'::regclass,'campaign_hosts'::regclass))
 FROM pg_constraint WHERE contype='f' AND conrelid IN
 ('habits'::regclass,'habit_targets'::regclass,'habit_totals'::regclass,'challenge_entries'::regclass,
 'campaign_hosts'::regclass,'campaigns'::regclass,'campaign_members'::regclass)`).Scan(&external, &local)
	if err != nil || external != 0 || local != 6 {
		t.Fatalf("external=%d local=%d err=%v", external, local, err)
	}
	s := repositories.Store{DB: db}
	err = s.Create(context.Background(), -1, "2026-12-31", domain.Goal{Name: "Teste", Pillar: "water", Unit: "cups", Target: 1})
	if err != domain.Unauthorized {
		t.Fatalf("missing account: %v", err)
	}
}
