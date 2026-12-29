package usecases

import (
	"bytes"
	"context"
	"crypto/rand"
	"image/jpeg"
	"io"
	"seven/feed/internal/domain"
	"strings"
	"wrench/storage"
)

type Reader interface {
	List(context.Context, domain.Viewer, domain.Query) (domain.Page, error)
}
type List struct{ Store Reader }

func (h List) Execute(ctx context.Context, v domain.Viewer, q domain.Query) (domain.Page, error) {
	if q.Before < 0 || q.Post < 0 || len(q.Handle) > 24 || strings.ContainsRune(q.Handle, 0) {
		return domain.Page{}, domain.Invalid
	}
	q.Handle = strings.ToLower(q.Handle)
	return h.Store.List(ctx, v, q)
}

type Rewards interface {
	Events(context.Context, string, string) ([]domain.Event, error)
}
type Events struct{ Source Rewards }

func (h Events) Execute(ctx context.Context, token, zone string) ([]domain.Event, error) {
	return h.Source.Events(ctx, token, zone)
}

type Creator interface {
	Insert(context.Context, domain.Viewer, domain.Draft, string, string) (int64, error)
	Finish(context.Context, int64) error
}
type Upload struct {
	domain.Draft
	Zone  string `json:"zone"`
	Event string `json:"event"`
	Photo []byte `json:"photo"`
}
type Create struct {
	Store   Creator
	Rewards Rewards
	Files   storage.Storage
}

func (h Create) Execute(ctx context.Context, v domain.Viewer, token string, in Upload) error {
	if err := in.Validate(v); err != nil {
		return err
	}
	if in.Text == "" && in.Event == "" && len(in.Photo) == 0 {
		return domain.Invalid
	}
	var event, key string
	if in.Event != "" {
		events, err := h.Rewards.Events(ctx, token, in.Zone)
		if err != nil {
			return err
		}
		for _, e := range events {
			if e.ID == in.Event {
				event = e.Label
				break
			}
		}
		if event == "" {
			return domain.Invalid
		}
	}
	var clean bytes.Buffer
	if len(in.Photo) > 0 {
		if len(in.Photo) > 1<<20 {
			return domain.Invalid
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(in.Photo))
		if err != nil || cfg.Width > 1600 || cfg.Height > 1600 || cfg.Width < 1 || cfg.Height < 1 {
			return domain.Invalid
		}
		img, err := jpeg.Decode(bytes.NewReader(in.Photo))
		if err != nil {
			return domain.Invalid
		}
		if err = jpeg.Encode(&clean, img, &jpeg.Options{Quality: 85}); err != nil || clean.Len() > 2<<20 {
			return domain.Invalid
		}
		key = "posts/" + rand.Text() + ".jpg"
	}
	id, err := h.Store.Insert(ctx, v, in.Draft, event, key)
	if err != nil || key == "" {
		return err
	}
	if err = h.Files.Put(ctx, key, &clean, storage.PutOptions{ContentType: "image/jpeg", MaxBytes: 2 << 20}); err != nil {
		return err
	}
	return h.Store.Finish(ctx, id)
}

type Photos interface {
	Photo(context.Context, domain.Viewer, int64) (string, error)
}
type Photo struct {
	Store Photos
	Files storage.Storage
}

func (h Photo) Execute(ctx context.Context, v domain.Viewer, id int64) ([]byte, error) {
	key, err := h.Store.Photo(ctx, v, id)
	if err != nil {
		return nil, err
	}
	r, _, err := h.Files.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, 2<<20))
}

type Editor interface {
	Edit(context.Context, domain.Viewer, int64, domain.Draft) error
}
type Edit struct{ Store Editor }

func (h Edit) Execute(ctx context.Context, v domain.Viewer, id int64, d domain.Draft) error {
	if err := d.Validate(v); err != nil {
		return err
	}
	return h.Store.Edit(ctx, v, id, d)
}

type Remover interface {
	Remove(context.Context, domain.Viewer, int64) error
}
type Remove struct{ Store Remover }

func (h Remove) Execute(ctx context.Context, v domain.Viewer, id int64) error {
	if v.Ref == "" {
		return domain.Missing
	}
	return h.Store.Remove(ctx, v, id)
}

type Reporter interface {
	Report(context.Context, domain.Viewer, int64) error
}
type Report struct{ Store Reporter }

func (h Report) Execute(ctx context.Context, v domain.Viewer, id int64) error {
	return h.Store.Report(ctx, v, id)
}
