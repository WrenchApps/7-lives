package domain

import (
	"crypto/sha256"
	"errors"
	"regexp"
	"strings"
	"time"
)

var Invalid = errors.New("invalid input")
var Unauthorized = errors.New("unauthorized")

type Session struct {
	InviteAssessment bool      `json:"inviteAssessment"`
	Email            string    `json:"email"`
	ExpiresAt        time.Time `json:"expiresAt"`
}

var emailPattern = regexp.MustCompile(`^[a-z0-9_+%-]+(\.[a-z0-9_+%-]+)*@[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

func Email(raw string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(raw))
	if len(e) > 254 || !emailPattern.MatchString(e) {
		return "", Invalid
	}
	return e, nil
}
func TokenHash(raw string) []byte { sum := sha256.Sum256([]byte(raw)); return sum[:] }
