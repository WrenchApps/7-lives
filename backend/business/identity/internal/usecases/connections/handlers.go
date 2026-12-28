package connections

import (
	"context"
	"seven/identity/internal/domain"
	"strings"
	"unicode/utf8"
)

type Reader interface {
	Contacts(context.Context, []byte, string, string) ([]domain.Contact, error)
}
type Writer interface {
	ChangeContact(context.Context, []byte, string, string) error
}
type List struct{ Store Reader }
type Change struct{ Store Writer }

func (h List) Execute(ctx context.Context, token, list, query string) ([]domain.Contact, error) {
	if token == "" {
		return nil, domain.Unauthorized
	}
	query = strings.TrimPrefix(domain.NormalizeHandle(query), "@")
	switch list {
	case "search":
		if n := utf8.RuneCountInString(query); n < 2 || n > 60 || strings.ContainsRune(query, 0) {
			return nil, domain.Invalid
		}
	case "followers", "following", "incoming", "sent", "blocked":
		if query != "" {
			return nil, domain.Invalid
		}
	default:
		return nil, domain.Invalid
	}
	return h.Store.Contacts(ctx, domain.TokenHash(token), list, query)
}
func (h Change) Execute(ctx context.Context, token, action, handle string) error {
	if token == "" {
		return domain.Unauthorized
	}
	handle = domain.NormalizeHandle(handle)
	if !domain.ValidHandle(handle) {
		return domain.Invalid
	}
	switch action {
	case "follow", "unfollow", "accept", "decline", "remove", "block", "unblock":
		return h.Store.ChangeContact(ctx, domain.TokenHash(token), action, handle)
	default:
		return domain.Invalid
	}
}
