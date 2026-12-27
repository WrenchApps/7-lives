package domain

import "time"

type Host struct {
	ID     int64  `json:"id"`
	Church string `json:"church"`
	Zone   string `json:"zone"`
	Today  string `json:"today"`
}

type Publication struct {
	HostID     int64  `json:"hostId"`
	Pillar     string `json:"pillar"`
	Start      string `json:"start"`
	Visibility string `json:"visibility"`
}

func (p Publication) End() (string, error) {
	if p.HostID <= 0 || (p.Visibility != "PUBLIC" && p.Visibility != "PRIVATE") {
		return "", Invalid
	}
	end, err := ChallengeEnd(p.Pillar, p.Start)
	if err != nil || p.Start < "0001-01-01" || len(end) != len(time.DateOnly) {
		return "", Invalid
	}
	return end, nil
}

type Campaign struct {
	Invite     string         `json:"invite"`
	Church     string         `json:"church"`
	Zone       string         `json:"zone"`
	Visibility string         `json:"visibility"`
	Pillar     string         `json:"pillar"`
	Start      string         `json:"start"`
	End        string         `json:"end"`
	Open       bool           `json:"open"`
	Count      *int           `json:"count,omitempty"`
	Mine       *Participation `json:"mine,omitempty"`
}
type Participation struct {
	Habit     string `json:"habit"`
	Completed int    `json:"completed"`
	Status    string `json:"status"`
	Medal     bool   `json:"medal"`
}

func (c *Campaign) Resolve(today, habit string, total int, withdrawn, early bool) {
	e := Entry{Pillar: c.Pillar, Completed: total, End: c.End}
	e.Resolve(today, withdrawn)
	if !withdrawn && c.Open {
		e.Status = "registered"
		total = 0
	}
	c.Mine = &Participation{Habit: habit, Completed: total, Status: e.Status, Medal: !c.Open && !early}
}
