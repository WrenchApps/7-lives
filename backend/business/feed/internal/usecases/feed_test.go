package usecases_test

import (
	"bytes"
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"image"
	"image/jpeg"
	"os"
	"seven/feed/internal/domain"
	"seven/feed/internal/infra/repositories"
	"seven/feed/internal/usecases"
	"testing"
	"wrench/storage/local"
)

type emptyRewards struct{}

func (emptyRewards) Events(context.Context, string, string) ([]domain.Event, error) { return nil, nil }
func TestInvalidPost(t *testing.T) {
	h := usecases.Create{Rewards: emptyRewards{}}
	v := domain.Viewer{Ref: "private"}
	for _, in := range []usecases.Upload{{}, {Photo: []byte("invalid")}, {Event: "fake"}, {Photo: make([]byte, (1<<20)+1)}} {
		in.Audience = "followers"
		if err := h.Execute(t.Context(), v, "", in); err != domain.Invalid {
			t.Fatal(err)
		}
	}
	if err := h.Execute(t.Context(), v, "", usecases.Upload{Draft: domain.Draft{Text: "abc", Audience: "public"}}); err != domain.Forbidden {
		t.Fatal(err)
	}
}
func TestPersistenceAndCursor(t *testing.T) {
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
	// Isolate cleanup and media from any real posts in the Compose database.
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TEMP TABLE social_profiles (LIKE public.social_profiles INCLUDING ALL);
 CREATE TEMP TABLE feed_posts (LIKE public.feed_posts INCLUDING ALL);
 CREATE TEMP TABLE feed_reports (LIKE public.feed_reports INCLUDING ALL);
 CREATE TEMP TABLE social_blocks (LIKE public.social_blocks INCLUDING ALL);
 CREATE TEMP TABLE social_follows (LIKE public.social_follows INCLUDING ALL);`)
	must(err)
	ctx := t.Context()
	s := repositories.Store{DB: db}
	v := domain.Viewer{Account: 21, Public: true}
	must(db.QueryRow(`INSERT INTO social_profiles(account_id,card) VALUES(21,'{"handle":"ana","name":"Ana","public":true}') RETURNING feed_ref`).Scan(&v.Ref))
	dir := t.TempDir()
	disk, err := local.New(dir)
	must(err)
	create := usecases.Create{Store: s, Files: disk}
	draft := domain.Draft{Audience: "public", Text: "Teste"}
	for range 10 {
		must(create.Execute(ctx, v, "", usecases.Upload{Draft: draft}))
	}
	var buf bytes.Buffer
	must(jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 20, 20)), nil))
	buf.WriteString("private metadata")
	must(create.Execute(ctx, v, "", usecases.Upload{Draft: draft, Photo: buf.Bytes()}))
	first, err := s.List(ctx, v, domain.Query{})
	must(err)
	if len(first.Posts) != 10 || first.Next == 0 || !first.Posts[0].Photo {
		t.Fatal("first page")
	}
	must(create.Execute(ctx, v, "", usecases.Upload{Draft: draft}))
	last, err := s.List(ctx, v, domain.Query{Before: first.Next})
	must(err)
	if len(last.Posts) != 1 || last.Posts[0].ID >= first.Next || last.Next != 0 {
		t.Fatal("cursor")
	}
	id := first.Posts[0].ID
	key, err := s.Photo(ctx, v, id)
	must(err)
	reopened, err := local.New(dir)
	must(err)
	photo := usecases.Photo{Store: s, Files: reopened}
	other := domain.Viewer{Account: 22}
	data, err := photo.Execute(ctx, other, id)
	must(err)
	if bytes.Contains(data, []byte("private metadata")) {
		t.Fatal("metadata leaked")
	}
	if _, err = jpeg.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`UPDATE social_profiles SET card=jsonb_set(card,'{public}','false')`)
	must(err)
	if _, err = photo.Execute(ctx, other, id); err != domain.Missing {
		t.Fatal("private")
	}
	if err = s.Edit(ctx, domain.Viewer{Ref: "00000000-0000-0000-0000-000000000000"}, id, draft); err != domain.Missing {
		t.Fatal("foreign edit")
	}
	_, err = db.Exec("DELETE FROM social_profiles")
	must(err)
	if _, err = photo.Execute(ctx, v, id); err != domain.Missing {
		t.Fatal("removed profile")
	}
	must(s.Cleanup(ctx, reopened.Delete))
	exists, err := disk.Exists(ctx, key)
	must(err)
	if exists {
		t.Fatal("orphaned photo")
	}
}
