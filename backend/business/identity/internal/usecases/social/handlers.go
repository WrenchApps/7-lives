package social

import (
	"context"
	"seven/identity/internal/domain"
)

type Reader interface {
	Social(context.Context, []byte, string) (*domain.SocialCard, error)
}
type Writer interface {
	SaveSocial(context.Context, []byte, domain.SocialCard) error
}
type Remover interface {
	RemoveSocial(context.Context, []byte) error
}
type Verifier interface {
	Highlights(context.Context, string, string) (domain.Highlights, error)
}

type Get struct{ Store Reader }

func (h Get) Execute(ctx context.Context, token string) (*domain.SocialCard, error) {
	if token == "" {
		return nil, domain.Unauthorized
	}
	return h.Store.Social(ctx, domain.TokenHash(token), "")
}

type Visit struct{ Store Reader }

func (h Visit) Execute(ctx context.Context, token, handle string) (*domain.SocialCard, error) {
	if token == "" {
		return nil, domain.Unauthorized
	}
	handle = domain.NormalizeHandle(handle)
	if handle == "" {
		return nil, domain.Unavailable
	}
	return h.Store.Social(ctx, domain.TokenHash(token), handle)
}

type Save struct {
	Store   Writer
	Rewards Verifier
}

func (h Save) Execute(ctx context.Context, token, zone string, c domain.SocialCard) (*domain.SocialCard, error) {
	if token == "" {
		return nil, domain.Unauthorized
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if c.Tree != 0 || c.Level != 0 || len(c.Badges) > 0 {
		rewards, err := h.Rewards.Highlights(ctx, token, zone)
		if err != nil {
			return nil, err
		}
		if err = c.Verify(rewards); err != nil {
			return nil, err
		}
	}
	if err := h.Store.SaveSocial(ctx, domain.TokenHash(token), c); err != nil {
		return nil, err
	}
	return &c, nil
}

type Remove struct{ Store Remover }

func (h Remove) Execute(ctx context.Context, token string) error {
	if token == "" {
		return domain.Unauthorized
	}
	return h.Store.RemoveSocial(ctx, domain.TokenHash(token))
}

type Hider interface {
	HideSocial(context.Context, []byte) error
}
type Hide struct{ Store Hider }

func (h Hide) Execute(ctx context.Context, token string) error {
	if token == "" {
		return domain.Unauthorized
	}
	return h.Store.HideSocial(ctx, domain.TokenHash(token))
}
