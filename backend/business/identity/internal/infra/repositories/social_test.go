package repositories_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"seven/identity/internal/domain"
	"seven/identity/internal/infra/repositories"
	"seven/identity/internal/usecases/social"
	"strings"
	"testing"
	"time"
)

func TestSocialPrivacy(t *testing.T) {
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
	tokens := []string{rand.Text(), rand.Text()}
	for _, token := range tokens {
		var id int64
		must(db.QueryRow("INSERT INTO accounts(email,salt,digest) VALUES($1,'','') RETURNING id", rand.Text()+"@example.org").Scan(&id))
		defer db.Exec("DELETE FROM accounts WHERE id=$1", id)
		must(s.Start(ctx, id, domain.TokenHash(token), time.Now().Add(time.Hour)))
	}
	key := rand.Text()[:16]
	save := social.Save{Store: s}
	visit := social.Visit{Store: s}
	type outcome struct {
		token string
		err   error
	}
	results := make(chan outcome, 2)
	for i, token := range tokens {
		handle := key
		if i == 1 {
			handle = strings.ToLower(key)
		}
		go func() {
			_, e := save.Execute(ctx, token, "", domain.SocialCard{Name: "Exemplo", Handle: handle})
			results <- outcome{token, e}
		}()
	}
	winner, loser := <-results, <-results
	if winner.err != nil {
		winner, loser = loser, winner
	}
	must(winner.err)
	if loser.err != domain.HandleTaken {
		t.Fatal(loser.err)
	}
	if _, err = visit.Execute(ctx, loser.token, key); err != domain.Unavailable {
		t.Fatal("private")
	}
	if _, err = visit.Execute(ctx, winner.token, ""); err != domain.Unavailable {
		t.Fatal("empty handle")
	}
	_, err = save.Execute(ctx, winner.token, "", domain.SocialCard{Name: "Exemplo", Handle: key, Public: true})
	must(err)
	if _, err = visit.Execute(ctx, "expired", key); err != domain.Unauthorized {
		t.Fatal(err)
	}
	if _, err = visit.Execute(ctx, loser.token, key); err != nil {
		t.Fatal(err)
	}
	must(s.HideSocial(ctx, domain.TokenHash(winner.token)))
	if _, err = visit.Execute(ctx, loser.token, key); err != domain.Unavailable {
		t.Fatal("revoked")
	}
	must(s.RemoveSocial(ctx, domain.TokenHash(winner.token)))
	card, err := s.Social(ctx, domain.TokenHash(winner.token), "")
	must(err)
	if card != nil {
		t.Fatal("removed")
	}
}
