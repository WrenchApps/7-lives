package domain

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image/jpeg"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var HandleTaken = errors.New("handle taken")
var Unavailable = errors.New("profile unavailable")
var handlePattern = regexp.MustCompile("^[a-z0-9_]{3,24}$")

// Only fields explicitly chosen for the social card may cross this boundary.
type SocialCard struct {
	Handle   string   `json:"handle"`
	Name     string   `json:"name"`
	Bio      string   `json:"bio"`
	Photo    string   `json:"photo"`
	Church   string   `json:"church"`
	Pillars  []string `json:"pillars"`
	Badges   []string `json:"badges"`
	Level    int      `json:"level"`
	Tree     int      `json:"tree"`
	Requests bool     `json:"requests,omitempty"`
	Public   bool     `json:"public"`
}
type Highlights struct {
	Level  int
	Earned []string
}

func ValidHandle(s string) bool       { return handlePattern.MatchString(s) }
func NormalizeHandle(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func (c *SocialCard) Validate() error {
	c.Handle = NormalizeHandle(c.Handle)
	if c.Public {
		c.Requests = false
	}
	if !ValidHandle(c.Handle) {
		return Invalid
	}
	for field, limit := range map[*string]int{&c.Name: 60, &c.Bio: 240, &c.Church: 120} {
		*field = strings.TrimSpace(*field)
		if strings.ContainsRune(*field, 0) || utf8.RuneCountInString(*field) > limit {
			return Invalid
		}
	}
	if c.Name == "" || len(c.Badges) > 3 || len(c.Pillars) > len(pillars) || c.Tree < 0 || c.Level < 0 {
		return Invalid
	}
	if c.Pillars == nil {
		c.Pillars = []string{}
	}
	if c.Badges == nil {
		c.Badges = []string{}
	}
	for i, p := range c.Pillars {
		if !slices.Contains(pillars, p) || slices.Contains(c.Pillars[:i], p) {
			return Invalid
		}
	}
	if c.Photo != "" {
		const prefix = "data:image/jpeg;base64,"
		if !strings.HasPrefix(c.Photo, prefix) {
			return Invalid
		}
		data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(c.Photo, prefix))
		if err != nil || len(data) > 80*1024 {
			return Invalid
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width != cfg.Height || cfg.Width > 256 {
			return Invalid
		}
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			return Invalid
		}
		var out bytes.Buffer
		if jpeg.Encode(&out, img, &jpeg.Options{Quality: 85}) != nil {
			return Invalid
		}
		c.Photo = prefix + base64.StdEncoding.EncodeToString(out.Bytes())
	}
	return nil
}

func (c SocialCard) Verify(h Highlights) error {
	if (c.Level != 0 && c.Level != h.Level) || (c.Tree != 0 && c.Tree != h.Level) {
		return Invalid
	}
	for i, b := range c.Badges {
		if !slices.Contains(h.Earned, b) || slices.Contains(c.Badges[:i], b) {
			return Invalid
		}
	}
	return nil
}
