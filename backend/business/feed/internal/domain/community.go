package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Query struct {
	Before int64
	Handle string
	Post   int64
	Saved  bool
}
type Interaction struct {
	ID, Comment, Parent int64
	Action, Text        string
}

func (i *Interaction) Validate() error {
	i.Text = strings.TrimSpace(i.Text)
	if i.ID <= 0 || i.Parent < 0 || i.Comment < 0 || strings.ContainsRune(i.Text, 0) {
		return Invalid
	}
	switch i.Action {
	case "react":
		switch i.Text {
		case "like", "clap", "strength", "prayer", "inspire", "":
			return nil
		}
	case "save", "unsave":
		return nil
	case "delete":
		if i.Comment > 0 {
			return nil
		}
	case "comment", "edit":
		if i.Text != "" && utf8.RuneCountInString(i.Text) <= 600 && (i.Action == "comment" || i.Comment > 0) {
			return nil
		}
	}
	return Invalid
}

type Comment struct {
	ID      int64     `json:"id"`
	Parent  int64     `json:"parent"`
	Handle  string    `json:"handle"`
	Name    string    `json:"name"`
	Text    string    `json:"text"`
	Mine    bool      `json:"mine"`
	Created time.Time `json:"created"`
}
type Preferences struct {
	Requests     bool `json:"requests"`
	Interactions bool `json:"interactions"`
	Invites      bool `json:"invites"`
}
type Alert struct {
	Kind    string    `json:"kind"`
	Actor   string    `json:"actor"`
	Post    int64     `json:"post"`
	Invite  string    `json:"invite"`
	Created time.Time `json:"created"`
	Unread  bool      `json:"unread"`
}
type Inbox struct {
	Preferences Preferences `json:"preferences"`
	Items       []Alert     `json:"items"`
}
type Flag struct {
	Kind, Handle, Reason string
	ID                   int64
}
type Case struct {
	Avatar  string    `json:"avatar,omitempty"`
	ID      int64     `json:"id"`
	Kind    string    `json:"kind"`
	Handle  string    `json:"handle"`
	Reason  string    `json:"reason"`
	Text    string    `json:"text"`
	Photo   bool      `json:"photo"`
	Created time.Time `json:"created"`
}
