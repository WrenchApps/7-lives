package domain

type Branch struct {
	Total  int            `json:"total"`
	Months map[string]int `json:"months"`
}
type Tree struct {
	Month    string             `json:"month"`
	Stages   []string           `json:"stages"`
	Branches map[string]*Branch `json:"branches"`
}

// Each completed habit contributes once, even if several share a pillar.
func (a Activity) Tree(date string) Tree {
	tree := Tree{Month: date[:7], Branches: map[string]*Branch{}}
	for _, l := range levels {
		tree.Stages = append(tree.Stages, l.name)
	}
	for _, id := range pillarIDs {
		tree.Branches[id] = &Branch{Months: map[string]int{}}
	}
	for _, day := range a.Days {
		month := day.Date.Format("2006-01")
		for _, id := range day.Pillars {
			if b := tree.Branches[id]; b != nil {
				b.Total++
				b.Months[month]++
			}
		}
	}
	return tree
}
