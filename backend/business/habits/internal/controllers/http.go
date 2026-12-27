package controllers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"seven/habits/internal/domain"
	"seven/habits/internal/usecases"
	"time"
)

type Sessions interface {
	Owner(context.Context, string) (int64, error)
}
type API struct {
	Campaigns  usecases.Campaigns
	Publish    usecases.Publish
	Enroll     usecases.Enroll
	Leave      usecases.Leave
	Rewards    usecases.Rewards
	Challenges usecases.Challenges
	Join       usecases.Join
	Withdraw   usecases.Withdraw
	Sessions   Sessions
	Today      usecases.Today
	History    usecases.History
	Create     usecases.Create
	Record     usecases.Record
	Target     usecases.ChangeTarget
	Archive    usecases.Archive
}
type Calendar struct {
	Zone string `json:"zone"`
}
type Mutation struct {
	Calendar
	Date string `json:"date"`
}
type Item struct {
	Mutation
	ID int64 `json:"id"`
}

func (a API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	day, err := a.execute(w, r)
	if err == nil {
		json.NewEncoder(w).Encode(day)
		return
	}
	status := map[error]int{domain.Invalid: 400, domain.Unauthorized: 401, domain.Missing: 404, domain.Conflict: 409}[err]
	if status == 0 {
		status = 500
	}
	w.WriteHeader(status)
	io.WriteString(w, "{}")
}
func (a API) execute(w http.ResponseWriter, r *http.Request) (any, error) {
	var empty any
	if r.Method != "POST" {
		return empty, domain.Missing
	}
	cookie, err := r.Cookie("seven_session")
	if err != nil || cookie.Value == "" {
		return empty, domain.Unauthorized
	}
	ctx := r.Context()
	owner, err := a.Sessions.Owner(ctx, cookie.Value)
	if err != nil {
		return empty, err
	}

	var campaigns struct {
		Calendar
		Invite string
	}
	var publish struct {
		Calendar
		domain.Publication
	}
	var enroll struct {
		Item
		Invite string
	}
	var leave struct {
		Mutation
		Invite string
	}
	var read Calendar
	var history struct {
		Calendar
		Period, Anchor, Pillar string
	}
	var create struct {
		Mutation
		domain.Goal
	}
	var record struct {
		Item
		Total *int32 `json:"total"`
	}
	var target struct {
		Item
		Target int32 `json:"target"`
	}
	var join struct {
		Item
		Pillar string `json:"pillar"`
	}
	var withdrawal Item
	var archive Item
	var input any
	var cal *Calendar
	var edit *Mutation
	switch r.URL.Path {
	case "/campaigns":
		input = &campaigns
		cal = &campaigns.Calendar
	case "/publish":
		input = &publish
		cal = &publish.Calendar
	case "/enroll":
		input = &enroll
		edit = &enroll.Mutation
	case "/leave":
		input = &leave
		edit = &leave.Mutation
	case "/history":
		input = &history
		cal = &history.Calendar
	case "/join":
		input = &join
		edit = &join.Mutation
	case "/withdraw":
		input = &withdrawal
		edit = &withdrawal.Mutation
	case "/today", "/challenges", "/rewards":
		input = &read
		cal = &read
	case "/create":
		input = &create
		edit = &create.Mutation
	case "/record":
		input = &record
		edit = &record.Mutation
	case "/target":
		input = &target
		edit = &target.Mutation
	case "/archive":
		input = &archive
		edit = &archive.Mutation
	default:
		return empty, domain.Missing
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if dec.Decode(input) != nil || dec.Decode(&struct{}{}) != io.EOF {
		return empty, domain.Invalid
	}
	if edit != nil {
		cal = &edit.Calendar
	}
	now := time.Now()
	date, err := domain.LocalDate(now, cal.Zone)
	if err != nil {
		return empty, err
	}
	if edit != nil && edit.Date != date {
		return empty, domain.Conflict
	}
	switch r.URL.Path {
	case "/rewards":
		return a.Rewards.Execute(ctx, owner, date)
	case "/campaigns":
		return a.Campaigns.Execute(ctx, owner, date, campaigns.Invite, now)
	case "/publish":
		campaigns.Invite, err = a.Publish.Execute(ctx, owner, publish.Publication, now)
	case "/enroll":
		campaigns.Invite = enroll.Invite
		err = a.Enroll.Execute(ctx, owner, enroll.ID, date, enroll.Invite, now)
	case "/leave":
		campaigns.Invite = leave.Invite
		err = a.Leave.Execute(ctx, owner, date, leave.Invite, now)
	case "/history":
		return a.History.Execute(ctx, owner, date, history.Anchor, history.Period, history.Pillar)
	case "/join":
		err = a.Join.Execute(ctx, owner, join.ID, date, join.Pillar)
	case "/withdraw":
		err = a.Withdraw.Execute(ctx, owner, withdrawal.ID, date)
	case "/create":
		err = a.Create.Execute(ctx, owner, date, create.Goal)
	case "/record":
		err = a.Record.Execute(ctx, owner, date, record.ID, record.Total)
	case "/target":
		err = a.Target.Execute(ctx, owner, date, target.ID, target.Target)
	case "/archive":
		err = a.Archive.Execute(ctx, owner, date, archive.ID)
	}
	if err != nil {
		return empty, err
	}
	if campaigns.Invite != "" {
		return a.Campaigns.Execute(ctx, owner, date, campaigns.Invite, now)
	}
	if r.URL.Path == "/challenges" || r.URL.Path == "/join" || r.URL.Path == "/withdraw" {
		return a.Challenges.Execute(ctx, owner, date)
	}
	return a.Today.Execute(ctx, owner, date)
}
