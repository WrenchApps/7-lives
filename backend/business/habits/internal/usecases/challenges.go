package usecases

import (
	"context"
	"seven/habits/internal/domain"
)

type Board struct {
	Date    string             `json:"date"`
	Catalog []domain.Challenge `json:"catalog"`
	Habits  []Choice           `json:"habits"`
	Entries []domain.Entry     `json:"entries"`
}
type Choice struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Pillar string `json:"pillar"`
}

type ChallengeReader interface {
	Reader
	Entries(context.Context, int64, string) ([]domain.Entry, error)
}
type Challenges struct{ Store ChallengeReader }

func (h Challenges) Execute(ctx context.Context, owner int64, date string) (Board, error) {
	b := Board{Date: date, Catalog: domain.Catalog, Habits: []Choice{}}
	days, err := h.Store.Range(ctx, owner, date, date)
	if err != nil {
		return Board{}, err
	}
	for _, v := range days[date] {
		if !v.ArchiveTomorrow {
			b.Habits = append(b.Habits, Choice{v.ID, v.Name, v.Pillar})
		}
	}
	b.Entries, err = h.Store.Entries(ctx, owner, date)
	return b, err
}

type Joiner interface {
	Join(context.Context, int64, int64, string, string, string) error
}
type Join struct{ Store Joiner }

func (h Join) Execute(ctx context.Context, owner, id int64, date, pillar string) error {
	end, err := domain.ChallengeEnd(pillar, date)
	if err != nil || id <= 0 {
		return domain.Invalid
	}
	return h.Store.Join(ctx, owner, id, pillar, date, end)
}

type Withdrawer interface {
	Withdraw(context.Context, int64, int64, string) error
}
type Withdraw struct{ Store Withdrawer }

func (h Withdraw) Execute(ctx context.Context, owner, id int64, date string) error {
	if id <= 0 {
		return domain.Invalid
	}
	return h.Store.Withdraw(ctx, owner, id, date)
}
