package repositories_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"seven/habits/internal/domain"
	"seven/habits/internal/infra/repositories"
	"seven/habits/internal/usecases"
	"testing"
	"time"
)

func TestChallengeLifecycle(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires TEST_DATABASE_URL")
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := sql.Open("postgres", url)
	must(err)
	defer db.Close()
	ctx := context.Background()
	var owner int64
	must(db.QueryRow("INSERT INTO accounts(email,salt,digest) VALUES($1,'','') RETURNING id", rand.Text()+"@example.org").Scan(&owner))
	defer db.Exec("DELETE FROM accounts WHERE id=$1", owner)
	s := repositories.Store{DB: db}
	join := usecases.Join{Store: s}
	board := func(date string) usecases.Board {
		b, err := (usecases.Challenges{Store: s}).Execute(ctx, owner, date)
		must(err)
		return b
	}
	day := func(i int) string { return time.Date(2028, 2, 26+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly) }
	must(s.Create(ctx, owner, day(0), domain.Goal{Name: "Água", Pillar: "water", Unit: "cups", Target: 2}))
	id := board(day(0)).Habits[0].ID
	if join.Execute(ctx, owner+1, id, day(0), "water") != domain.Missing || join.Execute(ctx, owner, id, day(0), "food") != domain.Missing {
		t.Fatal("invalid choice")
	}
	for range 10 {
		must(s.Record(ctx, owner, id, day(0), 2))
	}
	for range 2 {
		must(join.Execute(ctx, owner, id, day(0), "water"))
	}
	entries := board(day(0)).Entries
	if len(entries) != 1 || entries[0].Completed != 1 || entries[0].End != day(6) {
		t.Fatal(entries)
	}
	must(s.ChangeTarget(ctx, owner, id, day(0), 3))
	for i := 1; i <= 6; i++ {
		must(s.Record(ctx, owner, id, day(i), 3))
	}
	if board(day(6)).Entries[0].Status != "pending" {
		t.Fatal("early medal")
	}
	must(s.Record(ctx, owner, id, day(6), 2))
	if board(day(6)).Entries[0].Completed != 6 {
		t.Fatal("correction")
	}
	must(s.Record(ctx, owner, id, day(6), 3))
	for range 2 {
		if board(day(7)).Entries[0].Status != "completed" {
			t.Fatal("completion")
		}
	}
	for _, test := range []struct{ day, xp int }{{6, 295}, {7, 395}, {7, 395}} {
		r, err := (usecases.Rewards{Store: s}).Execute(ctx, owner, day(test.day))
		must(err)
		if r.XP != test.xp {
			t.Fatal(r)
		}
	}
	if s.Withdraw(ctx, owner, entries[0].ID, day(7)) != domain.Conflict {
		t.Fatal("closed")
	}
	must(join.Execute(ctx, owner, id, day(7), "water"))
	current := board(day(7)).Entries[0]
	if s.Withdraw(ctx, owner+1, current.ID, day(7)) != domain.Conflict {
		t.Fatal("foreign withdrawal")
	}
	must(s.Withdraw(ctx, owner, current.ID, day(7)))
	must(s.Record(ctx, owner, id, day(7), 3))
	must(join.Execute(ctx, owner, id, day(7), "water"))
	must(s.Archive(ctx, owner, id, day(7)))
	a, err := s.Activity(ctx, owner, day(14))
	must(err)
	if a.Rewards().XP != 430 {
		t.Fatal(a)
	}
	entries = board(day(14)).Entries
	if entries[0].Status != "incomplete" || entries[0].Completed != 1 || entries[1].Status != "withdrawn" || entries[1].Completed != 0 {
		t.Fatal(entries)
	}
}
