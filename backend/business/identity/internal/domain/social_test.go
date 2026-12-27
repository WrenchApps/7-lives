package domain

import (
	"strings"
	"testing"
)

func TestSocialCard(t *testing.T) {
	c := SocialCard{Handle: " Nome_2 ", Name: " Ana ", Tree: 2, Level: 2, Badges: []string{"Primeiros passos"}}
	if c.Validate() != nil || c.Handle != "nome_2" || c.Name != "Ana" || c.Public {
		t.Fatal(c)
	}
	if c.Verify(Highlights{Level: 2, Earned: c.Badges}) != nil || c.Verify(Highlights{Level: 2}) != Invalid || c.Verify(Highlights{Level: 1, Earned: c.Badges}) != Invalid {
		t.Fatal("unverified highlights")
	}
	for _, bad := range []SocialCard{
		{Handle: "ab", Name: "A"}, {Handle: "a/b", Name: "A"}, {Handle: "abc", Name: " "}, {Handle: "abc", Name: "A", Bio: strings.Repeat("a", 241)},
		{Handle: "abc", Name: "A", Pillars: []string{"water", "water"}}, {Handle: "abc", Name: "A", Photo: "data:image/svg+xml,abc"},
	} {
		if bad.Validate() != Invalid {
			t.Fatal("accepted invalid card")
		}
	}
}
