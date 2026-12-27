package domain

import (
	"testing"
	"time"
)

func TestTree(t *testing.T) {
	a := Activity{}
	tree := a.Tree("2027-01-01")
	if len(tree.Branches) != 8 || len(tree.Stages) != 7 || tree.Stages[6] != "Inspirar" {
		t.Fatal(tree)
	}
	for _, b := range tree.Branches {
		if b.Total != 0 || len(b.Months) > 0 {
			t.Fatal(b)
		}
	}
	a.Days = []ActivityDay{
		{Date: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), Pillars: []string{"water", "water", "air"}},
		{Date: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC), Pillars: []string{"water"}},
	}
	tree = a.Tree("2027-04-01")
	w := tree.Branches["water"]
	if tree.Month != "2027-04" || w.Total != 3 || w.Months["2026-12"] != 2 || w.Months["2027-01"] != 0 || w.Months["2027-02"] != 1 || tree.Branches["air"].Total != 1 {
		t.Fatal(tree)
	}
	a.Days[1].Pillars = nil
	if a.Tree("2027-04-01").Branches["water"].Total != 2 {
		t.Fatal("correction")
	}
}
