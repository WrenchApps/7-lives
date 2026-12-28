package domain

import "testing"

func TestIdentity(t *testing.T) {
	email, err := Email(" TEST@Example.org ")
	if err != nil || email != "test@example.org" {
		t.Fatal(email, err)
	}
	for _, bad := range []string{"bad", "a@", "a..b@test.org", "x@-bad.org"} {
		if _, err := Email(bad); err != Invalid {
			t.Fatal(bad)
		}
	}
}
