package domain

import "testing"

func TestOrderAnswers(t *testing.T) {
	zero, two, seven, negative, over := 0, 2, 7, -1, 8
	for _, invalid := range [][]Answer{
		nil, {{"water", nil}}, {{"water", &negative}}, {{"rest", &over}}, {{"bad", &zero}}, {{"food", &zero}, {"food", &two}},
	} {
		if OrderAnswers(invalid) != Invalid {
			t.Fatal(invalid)
		}
	}
	answers := []Answer{{"faith", &seven}, {"exercise", &two}, {"water", &two}, {"sun", &zero}}
	if err := OrderAnswers(answers); err != nil {
		t.Fatal(err)
	}
	for i, key := range []string{"sun", "water", "exercise", "faith"} {
		if answers[i].Pillar != key {
			t.Fatal(answers)
		}
	}
}
