package repositories_test

import (
	"database/sql"
	_ "github.com/lib/pq"
	"os"
	"seven/feed/internal/domain"
	"seven/feed/internal/infra/repositories"
	"seven/feed/internal/usecases"
	"testing"
)

func TestCommunity(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires PostgreSQL")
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
	db.SetMaxOpenConns(1)
	for _, name := range []string{"social_profiles", "social_blocks", "social_follows", "feed_posts", "feed_comments", "feed_reactions", "feed_bookmarks", "feed_invites", "feed_preferences", "feed_cases", "feed_reports", "feed_moderators", "campaigns", "campaign_hosts"} {
		_, err = db.Exec("CREATE TEMP TABLE " + name + " (LIKE public." + name + " INCLUDING ALL)")
		must(err)
	}
	ctx := t.Context()
	s := repositories.Store{DB: db}
	actor := func(id int64, name string) domain.Viewer {
		v := domain.Viewer{Account: id, Public: true}
		must(db.QueryRow("INSERT INTO social_profiles(account_id,card) VALUES($1,jsonb_build_object('name',$2::text,'handle',$2,'public',true)) RETURNING feed_ref", id, name).Scan(&v.Ref))
		return v
	}
	a, b, m := actor(1, "ana"), actor(2, "bia"), actor(3, "mod")
	m.Moderator = true
	_, err = db.Exec(`INSERT INTO feed_moderators VALUES(3);
 INSERT INTO social_follows(follower,target,accepted) VALUES(2,1,true),(1,2,false);
 INSERT INTO campaign_hosts(account_id,church,zone)VALUES(1,'Teste','UTC');
 INSERT INTO campaigns VALUES('teste',1,'Teste','UTC','water','PRIVATE',current_date+2,current_date+3)`)
	must(err)
	id, err := s.Insert(ctx, a, domain.Draft{Audience: "followers", Text: "Texto"}, "", "")
	must(err)
	must(s.Invite(ctx, a, "teste", "bia"))
	if err = s.Invite(ctx, m, "teste", "bia"); err != domain.Missing {
		t.Fatal("wrong host", err)
	}
	inbox, err := s.Inbox(ctx, b)
	must(err)
	if len(inbox.Items) != 2 {
		t.Fatal(inbox)
	}
	must(s.Read(ctx, b))
	inbox, err = s.Inbox(ctx, b)
	must(err)
	if inbox.Items[0].Unread {
		t.Fatal("unread")
	}
	must(s.Preferences(ctx, b, domain.Preferences{}))
	inbox, err = s.Inbox(ctx, b)
	must(err)
	if len(inbox.Items) != 0 {
		t.Fatal(inbox)
	}
	change := func(v domain.Viewer, action, text string, c, parent int64) error {
		return (usecases.Interact{Store: s}).Execute(ctx, v, domain.Interaction{ID: id, Action: action, Text: text, Comment: c, Parent: parent})
	}
	must(change(b, "save", "", 0, 0))
	must(change(b, "react", "prayer", 0, 0))
	must(change(b, "react", "like", 0, 0))
	must(change(b, "comment", "Olá", 0, 0))
	thread, err := s.Thread(ctx, a, id)
	must(err)
	if len(thread) != 1 {
		t.Fatal(thread)
	}
	comment := thread[0].ID
	if err = change(a, "edit", "outro", comment, 0); err != domain.Missing {
		t.Fatal(err)
	}
	must(change(b, "edit", "Corrigido", comment, 0))
	must(change(a, "comment", "Resposta", 0, comment))
	inbox, err = s.Inbox(ctx, a)
	must(err)
	if len(inbox.Items) != 2 {
		t.Fatal(inbox)
	}
	page, err := s.List(ctx, b, domain.Query{Saved: true})
	must(err)
	if len(page.Posts) != 1 || page.Posts[0].Reactions != 1 || page.Posts[0].Comments != 2 {
		t.Fatal(page)
	}
	must(s.Flag(ctx, a, domain.Flag{Kind: "comment", ID: comment, Reason: "spam"}))
	if _, err = (usecases.Queue{Store: s}).Execute(ctx, a); err != domain.Forbidden {
		t.Fatal(err)
	}
	cases, err := s.Queue(ctx, m)
	must(err)
	if len(cases) != 1 || cases[0].Text != "Corrigido" {
		t.Fatal(cases)
	}
	must(s.Review(ctx, m, cases[0].ID, "hide"))
	thread, err = s.Thread(ctx, b, id)
	must(err)
	if len(thread) > 0 {
		t.Fatal(thread)
	}
	must(s.Flag(ctx, b, domain.Flag{Kind: "profile", Handle: "ana", Reason: "spam"}))
	_, err = db.Exec("UPDATE feed_posts SET photo_key='imagem-teste' WHERE id=$1", id)
	must(err)
	must(s.Report(ctx, b, id))
	cases, err = s.Queue(ctx, m)
	must(err)
	if len(cases) != 2 {
		t.Fatal(cases)
	}
	caseID := cases[1].ID
	if _, err = (usecases.Evidence{Store: s}).Execute(ctx, b, caseID); err != domain.Forbidden {
		t.Fatal("evidence should be restricted", err)
	}
	if err = (usecases.Review{Store: s}).Execute(ctx, b, caseID, "hide"); err != domain.Forbidden {
		t.Fatal("review should be restricted", err)
	}
	key, err := s.Evidence(ctx, m, caseID)
	must(err)
	if key != "imagem-teste" {
		t.Fatal("wrong evidence")
	}
	must(s.Review(ctx, m, caseID, "keep"))
	if _, err = s.Evidence(ctx, m, caseID); err != domain.Missing {
		t.Fatal("closed case", err)
	}
	must(s.Review(ctx, m, cases[0].ID, "hide"))
	page, err = s.List(ctx, a, domain.Query{Post: id})
	must(err)
	if len(page.Posts) > 0 {
		t.Fatal("suspended")
	}
}
