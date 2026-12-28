package controllers

import (
	"encoding/json"
	"io"
	"net/http"
	"seven/identity/internal/domain"
	"seven/identity/internal/usecases/assessment"
	"seven/identity/internal/usecases/connections"
	"seven/identity/internal/usecases/federation"
	"seven/identity/internal/usecases/getprofile"
	"seven/identity/internal/usecases/logout"
	"seven/identity/internal/usecases/saveprofile"
	"seven/identity/internal/usecases/session"
	"seven/identity/internal/usecases/social"
)

type API struct {
	Contacts          connections.List
	ChangeContact     connections.Change
	Social            social.Get
	Visit             social.Visit
	SaveSocial        social.Save
	HideSocial        social.Hide
	RemoveSocial      social.Remove
	GetAssessment     assessment.Get
	ConfirmAssessment assessment.Confirm
	DismissAssessment assessment.Dismiss
	GetProfile        getprofile.Handler
	SaveProfile       saveprofile.Handler
	Begin             federation.Begin
	Complete          federation.Complete
	LogoutURL         string
	Session           session.Handler
	Logout            logout.Handler
	Secure            bool
}

func decode(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	return dec.Decode(v) == nil && dec.Decode(&struct{}{}) == io.EOF
}

func (a API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	ctx := r.Context()
	cookie := &http.Cookie{Name: "seven_session", Path: "/api", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: a.Secure}
	var token string
	if c, err := r.Cookie(cookie.Name); err == nil {
		token = c.Value
	}
	var err error
	var result any = struct{}{}
	switch r.Method + " " + r.URL.Path {
	case "POST /auth/start":
		var input struct{ Register bool }
		if !decode(w, r, &input, 1024) {
			err = domain.Invalid
			break
		}
		var target string
		cookie.Name = "seven_flow"
		cookie.MaxAge = 600
		cookie.Value, target, err = a.Begin.Execute(ctx, input.Register)
		if err == nil {
			http.SetCookie(w, cookie)
			result = map[string]string{"url": target}
		}
	case "POST /auth/complete":
		var input struct{ State, Code string }
		if !decode(w, r, &input, 8192) {
			err = domain.Invalid
			break
		}
		flow, e := r.Cookie("seven_flow")
		if e != nil {
			err = domain.Unauthorized
			break
		}
		cookie.Value, err = a.Complete.Execute(ctx, flow.Value, input.State, input.Code)
		if err == nil {
			http.SetCookie(w, cookie)
		}
	case "GET /assessment":
		result, err = a.GetAssessment.Execute(ctx, token)
	case "POST /assessment/dismiss":
		err = a.DismissAssessment.Execute(ctx, token)
	case "PUT /assessment":
		var input struct {
			Answers []domain.Answer `json:"answers"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(&struct{}{}) != io.EOF {
			err = domain.Invalid
			break
		}
		result, err = a.ConfirmAssessment.Execute(ctx, token, input.Answers)
	case "POST /social/connections":
		var input struct{ List, Query string }
		if !decode(w, r, &input, 1024) {
			err = domain.Invalid
			break
		}
		result, err = a.Contacts.Execute(ctx, token, input.List, input.Query)
	case "POST /social/change":
		var input struct{ Action, Handle string }
		if !decode(w, r, &input, 1024) {
			err = domain.Invalid
			break
		}
		err = a.ChangeContact.Execute(ctx, token, input.Action, input.Handle)
	case "GET /social":
		result, err = a.Social.Execute(ctx, token)
	case "POST /social/view":
		var input struct {
			Handle string `json:"handle"`
		}
		if !decode(w, r, &input, 8192) {
			err = domain.Invalid
			break
		}
		result, err = a.Visit.Execute(ctx, token, input.Handle)
	case "PUT /social":
		var input struct {
			Zone string            `json:"zone"`
			Card domain.SocialCard `json:"card"`
		}
		if !decode(w, r, &input, 128*1024) {
			err = domain.Invalid
			break
		}
		result, err = a.SaveSocial.Execute(ctx, token, input.Zone, input.Card)
	case "POST /social/hide":
		err = a.HideSocial.Execute(ctx, token)
	case "DELETE /social":
		err = a.RemoveSocial.Execute(ctx, token)
	case "GET /profile":
		result, err = a.GetProfile.Execute(ctx, token)
	case "PATCH /profile":
		var edit domain.ProfileEdit
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		if dec.Decode(&edit) != nil || dec.Decode(&struct{}{}) != io.EOF {
			err = domain.Invalid
			break
		}
		result, err = a.SaveProfile.Execute(ctx, token, edit)
	case "GET /session":
		result, err = a.Session.Execute(ctx, token)
	case "POST /logout":
		err = a.Logout.Execute(ctx, token)
		if err == nil {
			result = map[string]string{"url": a.LogoutURL}
			cookie.MaxAge = -1
			http.SetCookie(w, cookie)
		}
	default:
		w.WriteHeader(404)
		return
	}
	switch err {
	case nil:
	case domain.HandleTaken:
		w.WriteHeader(409)
	case domain.Unavailable:
		w.WriteHeader(404)
	case domain.Invalid:
		w.WriteHeader(400)
	case domain.Unauthorized:
		w.WriteHeader(401)
	default:
		w.WriteHeader(500)
	}
	if err != nil {
		result = struct{}{}
	}
	json.NewEncoder(w).Encode(result)
}
