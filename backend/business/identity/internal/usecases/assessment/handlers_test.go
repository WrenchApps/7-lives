package assessment

import (
	"context"
	"seven/identity/internal/domain"
	"testing"
)

type memory struct {
	data      domain.Assessment
	writes    int
	dismissed bool
}

func (m *memory) Assessment(context.Context, []byte) (domain.Assessment, error) { return m.data, nil }
func (m *memory) SaveAssessment(_ context.Context, _ []byte, answers []domain.Answer) (domain.Assessment, error) {
	m.writes++
	m.data.Answers = answers
	return m.data, nil
}
func (m *memory) DismissAssessment(context.Context, []byte) error { m.dismissed = true; return nil }

func TestConfirmAndRead(t *testing.T) {
	ctx := context.Background()
	m := &memory{}
	get, confirm, dismiss := Get{m}, Confirm{m}, Dismiss{m}
	if _, err := get.Execute(ctx, ""); err != domain.Unauthorized {
		t.Fatal(err)
	}
	if err := dismiss.Execute(ctx, ""); err != domain.Unauthorized || m.dismissed {
		t.Fatal("no session")
	}
	if _, err := confirm.Execute(ctx, "", nil); err != domain.Unauthorized {
		t.Fatal(err)
	}
	zero := 0
	if _, err := confirm.Execute(ctx, "test", []domain.Answer{{Pillar: "faith", Days: &zero}}); err != nil {
		t.Fatal(err)
	}
	if _, err := confirm.Execute(ctx, "test", nil); err != domain.Invalid || m.writes != 1 {
		t.Fatal("empty replacement")
	}
	if err := dismiss.Execute(ctx, "test"); err != nil || !m.dismissed {
		t.Fatal(err)
	}
	saved, err := get.Execute(ctx, "test")
	if err != nil || len(saved.Answers) != 1 || *saved.Answers[0].Days != 0 {
		t.Fatal(saved, err)
	}
}
