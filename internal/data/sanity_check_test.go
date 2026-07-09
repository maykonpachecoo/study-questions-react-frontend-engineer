package data

import (
	"testing"

	"eng-front-question/internal/model"
)

func TestQuestionBankSanity(t *testing.T) {
	all := AllQuestions()
	seen := map[string]bool{}
	for _, q := range all {
		if seen[q.ID] {
			t.Errorf("ID duplicado: %s", q.ID)
		}
		seen[q.ID] = true
		if _, ok := q.Options[q.Correct]; !ok {
			t.Errorf("Correct %q não existe nas opções de %s", q.Correct, q.ID)
		}
		for _, k := range model.OptionKeys {
			if _, ok := q.Options[k]; !ok {
				t.Errorf("Falta opção %s em %s", k, q.ID)
			}
			if q.Options[k] == "" {
				t.Errorf("Opção %s vazia em %s", k, q.ID)
			}
		}
		if q.Prompt == "" || q.Explanation == "" {
			t.Errorf("Prompt/Explanation vazio em %s", q.ID)
		}
		if q.Reference == "" {
			t.Errorf("Reference vazio em %s", q.ID)
		}
	}
	t.Logf("Total: %d | Junior: %d | Pleno: %d | Senior: %d",
		len(all), len(QuestionsByLevel(model.LevelJunior)), len(QuestionsByLevel(model.LevelPleno)), len(QuestionsByLevel(model.LevelSenior)))
}
