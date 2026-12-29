package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"seven/feed/internal/domain"
)

type Habits struct {
	URL    string
	Client *http.Client
}

func (h Habits) Events(ctx context.Context, token, zone string) ([]domain.Event, error) {
	data, _ := json.Marshal(map[string]string{"zone": zone})
	req, err := http.NewRequestWithContext(ctx, "POST", h.URL+"/rewards", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "seven_session", Value: token})
	res, err := h.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 401:
		return nil, domain.Unauthorized
	case 400:
		return nil, domain.Invalid
	case 200:
	default:
		return nil, errors.New("rewards unavailable")
	}
	var r struct {
		Level  int
		Name   string
		Badges []struct {
			ID, Name      string
			Value, Target int
		}
	}
	if err = json.NewDecoder(res.Body).Decode(&r); err != nil {
		return nil, err
	}
	events := []domain.Event{}
	if r.Level > 0 {
		events = append(events, domain.Event{ID: fmt.Sprintf("tree:%d", r.Level), Label: "Árvore da Vida · " + r.Name})
	}
	for _, b := range r.Badges {
		if b.Value >= b.Target {
			events = append(events, domain.Event{ID: "badge:" + b.ID, Label: "Medalha · " + b.Name})
		}
		if b.ID == "streak" && b.Value >= 2 {
			events = append(events, domain.Event{ID: fmt.Sprintf("streak:%d", b.Value), Label: fmt.Sprintf("Sequência de %d dias completos", b.Value)})
		}
		if b.ID == "challenges" && b.Value > 0 {
			events = append(events, domain.Event{ID: fmt.Sprintf("challenges:%d", b.Value), Label: fmt.Sprintf("Desafios concluídos · %d", b.Value)})
		}
	}
	return events, nil
}
