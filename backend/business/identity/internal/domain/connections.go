package domain

type Contact struct {
	Handle    string `json:"handle"`
	Name      string `json:"name"`
	Public    bool   `json:"public"`
	Following bool   `json:"following"`
	Pending   bool   `json:"pending"`
}
