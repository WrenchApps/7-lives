package domain

import "time"

// Activity days are sorted by local calendar date, with one pillar per completed habit.
type ActivityDay struct {
	Date    time.Time
	Planned int
	Pillars []string
}

type Activity struct {
	Days                   []ActivityDay
	Individual, Collective int
	Assessed               bool
}
type XPSource struct {
	Label  string `json:"label"`
	Count  int    `json:"count"`
	Points int    `json:"points"`
}
type Badge struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Goal   string `json:"goal"`
	Value  int    `json:"value"`
	Target int    `json:"target"`
}
type Rewards struct {
	Tree    Tree       `json:"tree"`
	XP      int        `json:"xp"`
	Level   int        `json:"level"`
	Name    string     `json:"name"`
	Minimum int        `json:"minimum"`
	Next    int        `json:"next,omitempty"`
	Sources []XPSource `json:"sources"`
	Badges  []Badge    `json:"badges"`
}

func (a Activity) Rewards() Rewards {
	var habits, days, blocks, streak, best, assessment int
	var previous time.Time
	pillars := map[string]int{}
	for _, d := range a.Days {
		seen := map[string]bool{}
		for _, p := range d.Pillars {
			if !seen[p] {
				pillars[p]++
				seen[p] = true
			}
		}
		habits += len(d.Pillars)
		if d.Planned == 0 || len(d.Pillars) != d.Planned {
			continue
		}
		days++
		if !previous.AddDate(0, 0, 1).Equal(d.Date) {
			streak = 0
		}
		previous = d.Date
		streak++
		best = max(best, streak)
		if streak%7 == 0 {
			blocks++
		}
	}
	if a.Assessed {
		assessment = 1
	}
	r := Rewards{
		Sources: []XPSource{
			{"Hábitos cumpridos", habits, 10},
			{"Dias com todas as metas cumpridas", days, 25},
			{"Blocos de 7 dias completos seguidos", blocks, 50},
			{"Desafios individuais concluídos", a.Individual, 100},
			{"Desafios coletivos concluídos", a.Collective, 150},
			{"Primeira avaliação confirmada", assessment, 30},
		},
		Badges: []Badge{
			{"first", "Primeiros passos", "Cumpra seu primeiro hábito", habits, 1},
			{"water", "Cada gota conta", "Cumpra uma meta de água em 30 dias distintos", pillars["water"], 30},
			{"streak", "Determinação", "Complete todas as metas por 7 dias seguidos", best, 7},
			{"balance", "Equilíbrio", "Cumpra uma meta de cada um dos 8 pilares", len(pillars), 8},
			{"challenges", "Superação", "Conclua 5 desafios individuais ou coletivos", a.Individual + a.Collective, 5},
			{"faith", "Gratidão", "Pratique o pilar Confiança em Deus em 7 dias distintos", pillars["faith"], 7},
			{"community", "Inspiração", "Conclua seu primeiro desafio coletivo", a.Collective, 1},
		},
	}
	for _, s := range r.Sources {
		r.XP += s.Count * s.Points
	}
	r.setLevel()
	return r
}

var levels = []struct {
	name    string
	minimum int
}{
	{"Semente", 0}, {"Broto", 100}, {"Planta", 300}, {"Árvore", 600}, {"Florescer", 1000}, {"Frutificar", 1500}, {"Inspirar", 2100},
}

func (r *Rewards) setLevel() {
	for i, l := range levels {
		if r.XP < l.minimum {
			r.Next = l.minimum
			break
		}
		r.Level = i + 1
		r.Name = l.name
		r.Minimum = l.minimum
	}
}
