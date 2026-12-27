package usecases

import (
	"context"
	"crypto/rand"
	"seven/habits/internal/domain"
	"time"
)

type Community struct {
	Date      string             `json:"date"`
	Catalog   []domain.Challenge `json:"catalog"`
	Habits    []Choice           `json:"habits"`
	Hosts     []domain.Host      `json:"hosts"`
	Campaigns []domain.Campaign  `json:"campaigns"`
}
type CampaignReader interface {
	Reader
	Hosts(context.Context, int64, time.Time) ([]domain.Host, error)
	Campaigns(context.Context, int64, string, string, time.Time) ([]domain.Campaign, error)
}
type Campaigns struct{ Store CampaignReader }

func (h Campaigns) Execute(ctx context.Context, owner int64, date, invite string, now time.Time) (Community, error) {
	b := Community{Date: date, Catalog: domain.Catalog}
	var err error
	b.Habits, err = choices(ctx, h.Store, owner, date)
	if err != nil {
		return Community{}, err
	}
	b.Hosts, err = h.Store.Hosts(ctx, owner, now)
	if err != nil {
		return Community{}, err
	}
	b.Campaigns, err = h.Store.Campaigns(ctx, owner, date, invite, now)
	return b, err
}

type Publisher interface {
	Publish(context.Context, int64, domain.Publication, string, string, time.Time) error
}
type Publish struct{ Store Publisher }

func (h Publish) Execute(ctx context.Context, owner int64, p domain.Publication, now time.Time) (string, error) {
	end, err := p.End()
	if err != nil {
		return "", err
	}
	invite := rand.Text()
	return invite, h.Store.Publish(ctx, owner, p, end, invite, now)
}

type Enroller interface {
	Enroll(context.Context, int64, int64, string, string, time.Time) error
}
type Enroll struct{ Store Enroller }

func (h Enroll) Execute(ctx context.Context, owner, id int64, date, invite string, now time.Time) error {
	if id <= 0 || invite == "" {
		return domain.Invalid
	}
	return h.Store.Enroll(ctx, owner, id, date, invite, now)
}

type Leaver interface {
	Leave(context.Context, int64, string, string, time.Time) error
}
type Leave struct{ Store Leaver }

func (h Leave) Execute(ctx context.Context, owner int64, date, invite string, now time.Time) error {
	if invite == "" {
		return domain.Invalid
	}
	return h.Store.Leave(ctx, owner, date, invite, now)
}
