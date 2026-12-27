package domain

import (
	"testing"
	"time"
)

func TestRewards(t *testing.T) {
	a := Activity{}
	day := func(i int) ActivityDay {
		return ActivityDay{Date: time.Date(2028, 2, 23+i, 0, 0, 0, 0, time.UTC), Planned: 1, Pillars: []string{"water"}}
	}
	for i := range 14 {
		a.Days = append(a.Days, day(i))
		if i == 6 && a.Rewards().XP != 295 {
			t.Fatal("seven days")
		}
	}
	if a.Rewards().XP != 590 {
		t.Fatal("two blocks")
	}
	a.Days[6].Planned = 2
	if a.Rewards().XP != 515 {
		t.Fatal("partial day")
	}
	a.Days = append(a.Days[:9], a.Days[10:]...)
	if a.Rewards().XP != 430 {
		t.Fatal("missing day")
	}
	a.Days = []ActivityDay{{Date: day(0).Date, Planned: 9, Pillars: []string{"water", "water", "food", "exercise", "faith", "rest", "air", "sun", "balance"}}}
	a.Assessed = true
	a.Individual = 4
	a.Collective = 1
	r := a.Rewards()
	if r.XP != 695 {
		t.Fatal(r.XP)
	}
	for _, b := range r.Badges {
		want := map[string]int{"first": 9, "water": 1, "balance": 8, "faith": 1, "challenges": 5, "community": 1, "streak": 1}
		if b.Value != want[b.ID] {
			t.Fatal(b)
		}
	}
}

func TestLevelBoundaries(t *testing.T) {
	for i, xp := range []int{0, 100, 300, 600, 1000, 1500, 2100} {
		r := Rewards{XP: xp}
		r.setLevel()
		if r.Level != i+1 || r.Minimum != xp || (i == 6 && r.Next != 0) {
			t.Fatal(r)
		}
		if xp > 0 {
			r = Rewards{XP: xp - 1}
			r.setLevel()
			if r.Next != xp || r.Level != i {
				t.Fatal(r)
			}
		}
	}
}
