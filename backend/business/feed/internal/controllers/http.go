package controllers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"seven/feed/internal/domain"
	"seven/feed/internal/usecases"
)

type Sessions interface {
	Viewer(context.Context, string) (domain.Viewer, error)
}
type API struct {
	Interact    usecases.Interact
	Thread      usecases.Thread
	Invite      usecases.Invite
	Preferences usecases.Preferences
	Read        usecases.Read
	Inbox       usecases.Inbox
	Flag        usecases.Flag
	Queue       usecases.Queue
	Review      usecases.Review
	Evidence    usecases.Evidence
	Sessions    Sessions
	List        usecases.List
	Events      usecases.Events
	Create      usecases.Create
	Edit        usecases.Edit
	Photo       usecases.Photo
	Remove      usecases.Remove
	Report      usecases.Report
}

func (a API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	cookie, err := r.Cookie("seven_session")
	if err != nil || cookie.Value == "" {
		w.WriteHeader(401)
		return
	}
	ctx := r.Context()
	v, err := a.Sessions.Viewer(ctx, cookie.Value)
	var result any = struct{}{}
	if err == nil {
		limit := int64(16384)
		if r.URL.Path == "/create" {
			limit = 1500000
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
		dec.DisallowUnknownFields()
		decode := func(dest any) bool { return dec.Decode(dest) == nil && dec.Decode(&struct{}{}) == io.EOF }
		err = domain.Invalid
		switch r.Method + " " + r.URL.Path {
		case "POST /interact":
			var i domain.Interaction
			if decode(&i) {
				err = a.Interact.Execute(ctx, v, i)
			}
		case "POST /thread", "POST /evidence":
			var input struct{ ID int64 }
			if decode(&input) && input.ID > 0 {
				if r.URL.Path == "/thread" {
					result, err = a.Thread.Execute(ctx, v, input.ID)
				} else {
					var data []byte
					data, err = a.Evidence.Execute(ctx, v, input.ID)
					result = map[string][]byte{"photo": data}
				}
			}
		case "POST /invite":
			var input struct{ Invite, Handle string }
			if decode(&input) {
				err = a.Invite.Execute(ctx, v, input.Invite, input.Handle)
			}
		case "POST /notifications", "POST /read", "POST /queue":
			if decode(&struct{}{}) {
				switch r.URL.Path {
				case "/notifications":
					result, err = a.Inbox.Execute(ctx, v)
				case "/read":
					err = a.Read.Execute(ctx, v)
				case "/queue":
					result, err = a.Queue.Execute(ctx, v)
				}
			}
		case "POST /preferences":
			var p domain.Preferences
			if decode(&p) {
				err = a.Preferences.Execute(ctx, v, p)
			}
		case "POST /flag":
			var d domain.Flag
			if decode(&d) {
				err = a.Flag.Execute(ctx, v, d)
			}
		case "POST /review":
			var input struct {
				ID       int64
				Decision string
			}
			if decode(&input) && input.ID > 0 {
				err = a.Review.Execute(ctx, v, input.ID, input.Decision)
			}
		case "POST /list":
			var input domain.Query
			if decode(&input) {
				result, err = a.List.Execute(ctx, v, input)
			}
		case "POST /events":
			var input struct{ Zone string }
			if decode(&input) {
				result, err = a.Events.Execute(ctx, cookie.Value, input.Zone)
			}
		case "POST /create":
			var input usecases.Upload
			if decode(&input) {
				err = a.Create.Execute(ctx, v, cookie.Value, input)
			}
		case "POST /edit":
			var input struct {
				ID int64
				domain.Draft
			}
			if decode(&input) && input.ID > 0 {
				err = a.Edit.Execute(ctx, v, input.ID, input.Draft)
			}
		case "POST /remove", "POST /photo", "POST /report":
			var input struct{ ID int64 }
			if decode(&input) && input.ID > 0 {
				switch r.URL.Path {
				case "/remove":
					err = a.Remove.Execute(ctx, v, input.ID)
				case "/report":
					err = a.Report.Execute(ctx, v, input.ID)
				case "/photo":
					var photo []byte
					photo, err = a.Photo.Execute(ctx, v, input.ID)
					result = map[string][]byte{"photo": photo}
				}
			}
		default:
			w.WriteHeader(404)
			return
		}
	}
	if err != nil {
		status := map[error]int{domain.Invalid: 400, domain.Unauthorized: 401, domain.Forbidden: 403, domain.Missing: 404}[err]
		if status == 0 {
			status = 500
		}
		w.WriteHeader(status)
		result = struct{}{}
	}
	json.NewEncoder(w).Encode(result)
}
