package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"seven/identity/internal/domain"
)

type Habits struct {
	Client *http.Client
	URL    string
}

func (h Habits) Highlights(ctx context.Context, token, zone string) (domain.Highlights, error) {
	var result domain.Highlights
	body, err := json.Marshal(map[string]string{"zone": zone})
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.URL+"/rewards", bytes.NewReader(body))
	if err != nil {
		return result, err
	}
	req.AddCookie(&http.Cookie{Name: "seven_session", Value: token})
	req.Header.Set("Content-Type", "application/json")
	res, err := h.Client.Do(req)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 401:
		return result, domain.Unauthorized
	case 400:
		return result, domain.Invalid
	case 200:
	default:
		return result, errors.New("rewards unavailable")
	}
	var snapshot struct {
		Level  int
		Badges []struct {
			Name          string
			Value, Target int
		}
	}
	if err = json.NewDecoder(res.Body).Decode(&snapshot); err != nil {
		return result, err
	}
	result.Level = snapshot.Level
	for _, b := range snapshot.Badges {
		if b.Value >= b.Target {
			result.Earned = append(result.Earned, b.Name)
		}
	}
	return result, nil
}
