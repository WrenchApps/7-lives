package repositories_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"seven/identity/internal/domain"
	"seven/identity/internal/infra/repositories"
	"seven/identity/internal/usecases/connections"
	"strings"
	"testing"
	"time"
)

func TestConnections(t *testing.T) {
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
	s := repositories.Store{DB: db}
	ctx := context.Background()
	a, b := strings.ToLower(rand.Text()[:14]), strings.ToLower(rand.Text()[:14])
	for _, name := range []string{a, b} {
		var id int64
		must(db.QueryRow("INSERT INTO accounts(email) VALUES($1) RETURNING id", name+"@example.org").Scan(&id))
		defer db.Exec("DELETE FROM accounts WHERE id=$1", id)
		must(s.Start(ctx, id, domain.TokenHash(name), time.Now().Add(time.Hour)))
		must(s.SaveSocial(ctx, domain.TokenHash(name), domain.SocialCard{Handle: name, Name: name, Public: name == a, Requests: name == b}))
	}
	change := connections.Change{Store: s}
	list := connections.List{Store: s}
	check := func(token, group, q string, n int) {
		t.Helper()
		items, e := list.Execute(ctx, token, group, q)
		must(e)
		if len(items) != n {
			t.Fatal(group, len(items))
		}
	}
	visit := func(token, target string, want error) {
		t.Helper()
		_, e := s.Social(ctx, domain.TokenHash(token), target)
		if e != want {
			t.Fatal("visit", e)
		}
	}
	if _, e := list.Execute(ctx, "bad", "followers", ""); e != domain.Unauthorized {
		t.Fatal(e)
	}
	check(a, "search", b[:9], 0)
	check(a, "search", "@"+b, 1)
	if change.Execute(ctx, a, "follow", a) != domain.Unavailable {
		t.Fatal("self")
	}
	must(change.Execute(ctx, a, "follow", b))
	must(change.Execute(ctx, a, "follow", b))
	check(b, "incoming", "", 1)
	visit(a, b, domain.Unavailable)
	if change.Execute(ctx, a, "accept", b) != domain.Unavailable {
		t.Fatal("wrong recipient")
	}
	must(change.Execute(ctx, b, "decline", a))
	check(a, "sent", "", 0)
	must(change.Execute(ctx, a, "follow", b))
	must(change.Execute(ctx, b, "accept", a))
	visit(a, b, nil)
	must(change.Execute(ctx, b, "remove", a))
	visit(a, b, domain.Unavailable)
	must(change.Execute(ctx, b, "follow", a))
	check(a, "followers", "", 1)
	must(s.HideSocial(ctx, domain.TokenHash(a)))
	check(a, "followers", "", 0)
	must(s.SaveSocial(ctx, domain.TokenHash(a), domain.SocialCard{Handle: a, Name: a, Public: true}))
	must(change.Execute(ctx, b, "follow", a))
	must(change.Execute(ctx, a, "follow", b))
	must(change.Execute(ctx, b, "block", a))
	visit(b, a, domain.Unavailable)
	check(b, "following", "", 0)
	check(a, "sent", "", 0)
	check(a, "search", b, 0)
	check(b, "blocked", "", 1)
	if change.Execute(ctx, a, "follow", b) != domain.Unavailable {
		t.Fatal("blocked")
	}
	must(change.Execute(ctx, b, "unblock", a))
	check(b, "following", "", 0)
	must(change.Execute(ctx, b, "follow", a))
	must(s.RemoveSocial(ctx, domain.TokenHash(a)))
	check(b, "following", "", 0)
}
