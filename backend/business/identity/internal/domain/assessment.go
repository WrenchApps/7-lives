package domain

import (
	"slices"
	"time"
)

var pillars = []string{"food", "water", "sun", "exercise", "air", "rest", "balance", "faith"}

type Answer struct {
	Pillar string `json:"pillar"`
	Days   *int   `json:"days"`
}

type Assessment struct {
	CompletedAt *time.Time `json:"completedAt"`
	Answers     []Answer   `json:"answers"`
}

// Unanswered pillars are omitted. An explicit zero is a valid answer.
func OrderAnswers(answers []Answer) error {
	if len(answers) == 0 || len(answers) > len(pillars) {
		return Invalid
	}
	seen := map[string]bool{}
	for _, a := range answers {
		if !slices.Contains(pillars, a.Pillar) || seen[a.Pillar] || a.Days == nil || *a.Days < 0 || *a.Days > 7 {
			return Invalid
		}
		seen[a.Pillar] = true
	}
	slices.SortFunc(answers, func(a, b Answer) int {
		if *a.Days != *b.Days {
			return *a.Days - *b.Days
		}
		return slices.Index(pillars, a.Pillar) - slices.Index(pillars, b.Pillar)
	})
	return nil
}
