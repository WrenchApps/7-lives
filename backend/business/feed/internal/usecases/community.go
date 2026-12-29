package usecases

import (
	"context"
	"io"
	"seven/feed/internal/domain"
	"strings"
	"unicode/utf8"
	"wrench/storage"
)

type InteractStore interface {
	Interact(ctx context.Context, v domain.Viewer, i domain.Interaction) error
}
type Interact struct{ Store InteractStore }

func (h Interact) Execute(ctx context.Context, v domain.Viewer, i domain.Interaction) error {
	if v.Ref == "" {
		return domain.Forbidden
	}
	if err := i.Validate(); err != nil {
		return err
	}
	return h.Store.Interact(ctx, v, i)
}

type ThreadStore interface {
	Thread(ctx context.Context, v domain.Viewer, id int64) ([]domain.Comment, error)
}
type Thread struct{ Store ThreadStore }

func (h Thread) Execute(ctx context.Context, v domain.Viewer, id int64) ([]domain.Comment, error) {
	if id <= 0 {
		return nil, domain.Invalid
	}
	return h.Store.Thread(ctx, v, id)
}

type InviteStore interface {
	Invite(ctx context.Context, v domain.Viewer, invite, handle string) error
}
type Invite struct{ Store InviteStore }

func (h Invite) Execute(ctx context.Context, v domain.Viewer, invite, handle string) error {
	handle = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(handle)), "@")
	if v.Ref == "" || len(invite) > 150 || invite == "" || handle == "" || len(handle) > 24 {
		return domain.Invalid
	}
	return h.Store.Invite(ctx, v, invite, handle)
}

type PreferencesStore interface {
	Preferences(ctx context.Context, v domain.Viewer, p domain.Preferences) error
}
type Preferences struct{ Store PreferencesStore }

func (h Preferences) Execute(ctx context.Context, v domain.Viewer, p domain.Preferences) error {

	return h.Store.Preferences(ctx, v, p)
}

type ReadStore interface {
	Read(ctx context.Context, v domain.Viewer) error
}
type Read struct{ Store ReadStore }

func (h Read) Execute(ctx context.Context, v domain.Viewer) error {

	return h.Store.Read(ctx, v)
}

type InboxStore interface {
	Inbox(ctx context.Context, v domain.Viewer) (domain.Inbox, error)
}
type Inbox struct{ Store InboxStore }

func (h Inbox) Execute(ctx context.Context, v domain.Viewer) (domain.Inbox, error) {

	return h.Store.Inbox(ctx, v)
}

type FlagStore interface {
	Flag(ctx context.Context, v domain.Viewer, d domain.Flag) error
}
type Flag struct{ Store FlagStore }

func (h Flag) Execute(ctx context.Context, v domain.Viewer, d domain.Flag) error {
	d.Reason = strings.TrimSpace(d.Reason)
	if d.Reason == "" || utf8.RuneCountInString(d.Reason) > 300 || strings.ContainsRune(d.Reason, 0) {
		return domain.Invalid
	}
	return h.Store.Flag(ctx, v, d)
}

type QueueStore interface {
	Queue(ctx context.Context, v domain.Viewer) ([]domain.Case, error)
}
type Queue struct{ Store QueueStore }

func (h Queue) Execute(ctx context.Context, v domain.Viewer) ([]domain.Case, error) {
	if !v.Moderator {
		return nil, domain.Forbidden
	}
	return h.Store.Queue(ctx, v)
}

type ReviewStore interface {
	Review(ctx context.Context, v domain.Viewer, id int64, decision string) error
}
type Review struct{ Store ReviewStore }

func (h Review) Execute(ctx context.Context, v domain.Viewer, id int64, decision string) error {
	if !v.Moderator {
		return domain.Forbidden
	}
	if decision != "keep" && decision != "hide" {
		return domain.Invalid
	}
	return h.Store.Review(ctx, v, id, decision)
}

type EvidenceStore interface {
	Evidence(context.Context, domain.Viewer, int64) (string, error)
}
type Evidence struct {
	Store EvidenceStore
	Files storage.Storage
}

func (h Evidence) Execute(ctx context.Context, v domain.Viewer, id int64) ([]byte, error) {
	if !v.Moderator {
		return nil, domain.Forbidden
	}
	key, err := h.Store.Evidence(ctx, v, id)
	if err != nil {
		return nil, err
	}
	file, _, err := h.Files.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, 2<<20))
}
