package usecases

import (
	"context"
	"seven/habits/internal/domain"
)

type ActivityReader interface {
	Activity(context.Context, int64, string) (domain.Activity, error)
}
type Rewards struct{ Store ActivityReader }

func (h Rewards) Execute(ctx context.Context, owner int64, date string) (domain.Rewards, error) {
	a, err := h.Store.Activity(ctx, owner, date)
	if err != nil {
		return domain.Rewards{}, err
	}
	r := a.Rewards()
	r.Tree = a.Tree(date)
	return r, nil
}
