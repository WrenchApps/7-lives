package domain

import "time"

type Challenge struct {
	Pillar string `json:"pillar"`
	Title  string `json:"title"`
	Days   int    `json:"days"`
}

var Catalog = []Challenge{
	{"water", "Hidratação", 7},
	{"exercise", "Caminhada", 21},
	{"food", "Alimentação", 30},
	{"faith", "Reflexão", 40},
}

type Entry struct {
	ID        int64  `json:"id"`
	Pillar    string `json:"pillar"`
	Habit     string `json:"habit"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Completed int    `json:"completed"`
	Status    string `json:"status"`
}

func (e *Entry) Resolve(today string, withdrawn bool) {
	for _, c := range Catalog {
		if e.Pillar != c.Pillar {
			continue
		}
		switch {
		case withdrawn:
			e.Status = "withdrawn"
		case today <= e.End && e.Completed == c.Days:
			e.Status = "pending"
		case today <= e.End:
			e.Status = "active"
		case e.Completed == c.Days:
			e.Status = "completed"
		default:
			e.Status = "incomplete"
		}
		return
	}
}

func ChallengeEnd(pillar, date string) (string, error) {
	start, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return "", Invalid
	}
	for _, c := range Catalog {
		if c.Pillar == pillar {
			return start.AddDate(0, 0, c.Days-1).Format(time.DateOnly), nil
		}
	}
	return "", Invalid
}
