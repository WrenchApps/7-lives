package repositories_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "github.com/lib/pq"
	"os"
	"seven/identity/internal/domain"
	"seven/identity/internal/infra/repositories"
	"seven/identity/internal/usecases/logout"
	"seven/identity/internal/usecases/session"
	"strings"
	"testing"
	"time"
)

func TestConcurrentRegistrationAndSession(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires TEST_DATABASE_URL")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := repositories.Store{DB: db}
	email := strings.ToLower(rand.Text()) + "@example.org"
	defer db.Exec("DELETE FROM accounts WHERE email=$1", email)
	id := domain.Identity{Issuer: "https://example.org", Subject: rand.Text(), Email: email}
	results := make(chan error, 10)
	for range 10 {
		go func() { _, e := s.Resolve(ctx, id); results <- e }()
	}
	for range 10 {
		if e := <-results; e != nil {
			t.Fatal(e)
		}
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM accounts WHERE email=$1", email).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	owner, err := s.Resolve(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	id.Subject = rand.Text()
	if other, e := s.Resolve(ctx, id); e != nil || other == owner {
		t.Fatal("email collision")
	}
	token := rand.Text()
	if err = s.Start(ctx, owner, domain.TokenHash(token), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	check := session.New(s)
	if current, err := check.Execute(ctx, token); err != nil || current.Email != email {
		t.Fatal(err)
	}
	if err := logout.New(s).Execute(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := check.Execute(ctx, token); err != domain.Unauthorized {
		t.Fatal("revocation")
	}
	expired := rand.Text()
	err = s.Start(ctx, owner, domain.TokenHash(expired), time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := check.Execute(ctx, expired); err != domain.Unauthorized {
		t.Fatal("expiry")
	}
	if err := logout.New(s).Execute(ctx, expired); err != domain.Unauthorized {
		t.Fatal("expired write")
	}
}

func TestFlowBoundToBrowserAndConsumedOnce(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires TEST_DATABASE_URL")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := repositories.Store{DB: db}
	key := domain.TokenHash(rand.Text())
	a := domain.Authorization{State: rand.Text(), Nonce: rand.Text(), Verifier: rand.Text()}
	if err := s.Begin(ctx, key, a); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Consume(ctx, key, "other"); err != domain.Unauthorized {
		t.Fatal("wrong state", err)
	}
	if _, err := s.Consume(ctx, domain.TokenHash(rand.Text()), a.State); err != domain.Unauthorized {
		t.Fatal("wrong browser", err)
	}
	if got, err := s.Consume(ctx, key, a.State); err != nil || got != a {
		t.Fatal("valid flow", err)
	}
	if _, err := s.Consume(ctx, key, a.State); err != domain.Unauthorized {
		t.Fatal("replay", err)
	}
}
