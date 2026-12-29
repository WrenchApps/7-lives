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
	Sessions Sessions
	List     usecases.List
	Events   usecases.Events
	Create   usecases.Create
	Edit     usecases.Edit
	Photo    usecases.Photo
	Remove   usecases.Remove
	Report   usecases.Report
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
		case "POST /list":
			var input struct {
				Before int64
				Handle string
			}
			if decode(&input) {
				result, err = a.List.Execute(ctx, v, input.Before, input.Handle)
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
