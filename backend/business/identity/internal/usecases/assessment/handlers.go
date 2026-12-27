package assessment

import (
	"context"
	"seven/identity/internal/domain"
)

type Reader interface {
	Assessment(context.Context, []byte) (domain.Assessment, error)
}
type Writer interface {
	SaveAssessment(context.Context, []byte, []domain.Answer) (domain.Assessment, error)
}
type Invitations interface {
	DismissAssessment(context.Context, []byte) error
}

type Get struct{ Store Reader }

func (h Get) Execute(ctx context.Context, token string) (domain.Assessment, error) {
	if token == "" {
		return domain.Assessment{}, domain.Unauthorized
	}
	return h.Store.Assessment(ctx, domain.TokenHash(token))
}

type Confirm struct{ Store Writer }

func (h Confirm) Execute(ctx context.Context, token string, answers []domain.Answer) (domain.Assessment, error) {
	if token == "" {
		return domain.Assessment{}, domain.Unauthorized
	}
	if err := domain.OrderAnswers(answers); err != nil {
		return domain.Assessment{}, err
	}
	return h.Store.SaveAssessment(ctx, domain.TokenHash(token), answers)
}

type Dismiss struct{ Store Invitations }

func (h Dismiss) Execute(ctx context.Context, token string) error {
	if token == "" {
		return domain.Unauthorized
	}
	return h.Store.DismissAssessment(ctx, domain.TokenHash(token))
}
