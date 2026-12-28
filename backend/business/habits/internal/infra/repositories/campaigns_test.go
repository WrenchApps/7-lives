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

func TestCampaignPrivacy(t *testing.T) {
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
	s := repositories.Store{DB: db}
	now := time.Date(2028, 5, 10, 2, 0, 0, 0, time.UTC)
	date := "2028-05-09"
	board := func(owner int64, invite string) usecases.Community {
		b, err := (usecases.Campaigns{Store: s}).Execute(ctx, owner, date, invite, now)
		must(err)
		return b
	}
	account := func() int64 {
		var id int64
		must(db.QueryRow("INSERT INTO accounts(email,salt,digest) VALUES($1,'','') RETURNING id", rand.Text()+"@example.org").Scan(&id))
		must(s.Create(ctx, id, date, domain.Goal{Name: "Água", Pillar: "water", Unit: "cups", Target: 2}))
		return id
	}
	host, one, two := account(), account(), account()
	defer cleanupAccount(t, db, host)
	defer cleanupAccount(t, db, one)
	defer cleanupAccount(t, db, two)
	var id int64
	must(db.QueryRow("INSERT INTO campaign_hosts(account_id,church,zone) VALUES($1,'Exemplo','America/Sao_Paulo') RETURNING id", host).Scan(&id))
	defer db.Exec("DELETE FROM campaigns WHERE host_id=$1", id)
	p := domain.Publication{HostID: id, Start: date, Pillar: "water", Visibility: "PRIVATE"}
	pub := usecases.Publish{Store: s}
	if _, err := pub.Execute(ctx, host, p, now); err != domain.Conflict {
		t.Fatal("today")
	}
	p.Start = "2028-05-10"
	if _, err := pub.Execute(ctx, one, p, now); err != domain.Conflict {
		t.Fatal("unauthorized")
	}
	key, err := pub.Execute(ctx, host, p, now)
	must(err)
	find := func(owner int64, invite, want string) *domain.Campaign {
		for _, c := range board(owner, invite).Campaigns {
			if c.Invite == want {
				return &c
			}
		}
		return nil
	}
	if find(one, "", key) != nil || find(one, "invalid", key) != nil || find(one, key, key) == nil {
		t.Fatal("private catalog")
	}
	p.Visibility = "PUBLIC"
	public, err := pub.Execute(ctx, host, p, now)
	must(err)
	if find(two, "", public) == nil {
		t.Fatal("public catalog")
	}
	a, b := board(one, "").Habits[0].ID, board(two, "").Habits[0].ID
	enroll := func(owner, habit int64, invite string) error {
		return (usecases.Enroll{Store: s}).Execute(ctx, owner, habit, date, invite, now)
	}
	if enroll(one, b, key) != domain.Conflict || enroll(one, a, "invalid") != domain.Conflict {
		t.Fatal("invalid enrollment")
	}
	must(enroll(one, a, public))
	for range 2 {
		must(enroll(one, a, key))
	}
	must(enroll(two, b, key))
	if find(one, "", key).Mine.Medal || find(one, "", key).Mine.Status != "registered" {
		t.Fatal("early participation")
	}
	admin := find(host, "", key)
	if *admin.Count != 2 || admin.Mine != nil || find(one, "", key).Count != nil {
		t.Fatal("privacy")
	}
	must(s.Leave(ctx, two, date, key, now))
	if *find(host, "", key).Count != 1 || enroll(two, b, key) != domain.Conflict {
		t.Fatal("withdrawal")
	}
	now = now.Add(time.Hour)
	date = "2028-05-10"
	if !find(one, "", key).Mine.Medal {
		t.Fatal("participation")
	}
	if enroll(two, b, public) != domain.Conflict || find(two, "", key).Mine.Medal {
		t.Fatal("deadline")
	}
	for i := range 7 {
		date = now.AddDate(0, 0, i).Format(time.DateOnly)
		must(s.Record(ctx, one, a, date, 2))
	}
	if find(one, "", key).Mine.Status != "pending" {
		t.Fatal("early completion")
	}
	must(s.Leave(ctx, one, date, public, now.AddDate(0, 0, 6)))
	date = "2028-05-17"
	now = now.AddDate(0, 0, 7)
	for account, want := range map[int64]int{one: 445, host: 0, two: 0} {
		a, err := s.Activity(ctx, account, date)
		must(err)
		if a.Rewards().XP != want {
			t.Fatal(a)
		}
	}
	if !find(one, "", public).Mine.Medal {
		t.Fatal("lost participation")
	}
	if find(one, "", key).Mine.Status != "completed" || find(one, "", public).Mine.Status != "withdrawn" || *find(host, "", public).Count != 0 {
		t.Fatal("closing")
	}
}
