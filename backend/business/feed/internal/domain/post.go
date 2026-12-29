package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	Invalid      = errors.New("invalid")
	Unauthorized = errors.New("session required")
	Missing      = errors.New("post unavailable")
	Forbidden    = errors.New("profile or audience unavailable")
)

type Viewer struct {
	Moderator bool
	Account   int64
	Ref       string
	Public    bool
}
type Post struct {
	Reaction  string    `json:"reaction"`
	Reactions int       `json:"reactions"`
	Comments  int       `json:"comments"`
	Saved     bool      `json:"saved"`
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Handle    string    `json:"handle"`
	Text      string    `json:"text"`
	Event     string    `json:"event"`
	Audience  string    `json:"audience"`
	Photo     bool      `json:"photo"`
	Mine      bool      `json:"mine"`
	Created   time.Time `json:"created"`
}
type Page struct {
	Moderator bool   `json:"moderator"`
	Posts     []Post `json:"posts"`
	Next      int64  `json:"next"`
	Profile   bool   `json:"profile"`
	Public    bool   `json:"public"`
}
type Draft struct {
	Text     string `json:"text"`
	Audience string `json:"audience"`
}

func (d *Draft) Validate(v Viewer) error {
	d.Text = strings.TrimSpace(d.Text)
	if d.Audience != "followers" && d.Audience != "public" || utf8.RuneCountInString(d.Text) > 2000 || strings.ContainsRune(d.Text, 0) {
		return Invalid
	}
	if v.Ref == "" || d.Audience == "public" && !v.Public {
		return Forbidden
	}
	return nil
}

type Event struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}
