package federation

import (
	"context"
	"crypto/rand"
	"golang.org/x/oauth2"
	"seven/identity/internal/domain"
	"time"
)

type Provider interface {
	URL(domain.Authorization, bool) string
	Exchange(context.Context, domain.Authorization, string) (domain.Identity, error)
}
type Flows interface {
	Begin(context.Context, []byte, domain.Authorization) error
	Consume(context.Context, []byte, string) (domain.Authorization, error)
}
type Accounts interface {
	Resolve(context.Context, domain.Identity) (int64, error)
	Start(context.Context, int64, []byte, time.Time) error
}
type Begin struct {
	Flows    Flows
	Provider Provider
}
type Complete struct {
	Flows    Flows
	Provider Provider
	Accounts Accounts
	TTL      time.Duration
}

func (h Begin) Execute(ctx context.Context, signup bool) (string, string, error) {
	key := rand.Text()
	a := domain.Authorization{State: rand.Text(), Nonce: rand.Text(), Verifier: oauth2.GenerateVerifier()}
	if err := h.Flows.Begin(ctx, domain.TokenHash(key), a); err != nil {
		return "", "", err
	}
	return key, h.Provider.URL(a, signup), nil
}

func (h Complete) Execute(ctx context.Context, key, state, code string) (string, error) {
	if key == "" || state == "" || code == "" {
		return "", domain.Invalid
	}
	hash := domain.TokenHash(key)
	flow, err := h.Flows.Consume(ctx, hash, state)
	if err != nil {
		return "", err
	}
	id, err := h.Provider.Exchange(ctx, flow, code)
	if err != nil {
		return "", err
	}
	owner, err := h.Accounts.Resolve(ctx, id)
	if err != nil {
		return "", err
	}
	token := rand.Text()
	return token, h.Accounts.Start(ctx, owner, domain.TokenHash(token), time.Now().Add(h.TTL))
}
