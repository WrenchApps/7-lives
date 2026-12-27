package repositories_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"seven/identity/internal/domain"
	"seven/identity/internal/infra/repositories"
	"testing"
	"time"
)

func TestPrivateAssessment(t *testing.T) {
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
	first, second := domain.TokenHash(rand.Text()), domain.TokenHash(rand.Text())
	for _, hash := range [][]byte{first, second} {
		var id int64
		err = db.QueryRow("INSERT INTO accounts(email,salt,digest) VALUES($1,'','') RETURNING id", rand.Text()+"@example.org").Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Exec("DELETE FROM accounts WHERE id=$1", id)
		if err = s.Start(ctx, id, hash, time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		if sess, err := s.Current(ctx, hash); err != nil || !sess.InviteAssessment {
			t.Fatal(sess, err)
		}
	}
	if err = s.DismissAssessment(ctx, first); err != nil {
		t.Fatal(err)
	}
	if sess, err := s.Current(ctx, first); err != nil || sess.InviteAssessment {
		t.Fatal(sess, err)
	}
	zero := 0
	answers := []domain.Answer{{Pillar: "faith", Days: &zero}}
	if saved, err := s.SaveAssessment(ctx, first, answers); err != nil || saved.CompletedAt == nil {
		t.Fatal(saved, err)
	}
	if err = s.DismissAssessment(ctx, first); err != nil {
		t.Fatal(err)
	}
	if saved, err := s.Assessment(ctx, first); err != nil || len(saved.Answers) != 1 || *saved.Answers[0].Days != 0 {
		t.Fatal(saved, err)
	}
	if other, err := s.Assessment(ctx, second); err != nil || other.CompletedAt != nil || len(other.Answers) != 0 {
		t.Fatal(other, err)
	}
	if err = s.End(ctx, first); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveAssessment(ctx, first, answers); err != domain.Unauthorized {
		t.Fatal(err)
	}
	if _, err = s.Assessment(ctx, first); err != domain.Unauthorized {
		t.Fatal(err)
	}
	if err = s.DismissAssessment(ctx, first); err != domain.Unauthorized {
		t.Fatal(err)
	}
}
