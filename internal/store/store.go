// Package store persiste o progresso do usuário (respostas dadas) em um
// arquivo JSON local, independente de onde o binário é executado.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Attempt registra uma resposta dada pelo usuário a uma pergunta.
type Attempt struct {
	QuestionID string    `json:"question_id"`
	Selected   string    `json:"selected"`
	Correct    bool      `json:"correct"`
	AnsweredAt time.Time `json:"answered_at"`
}

// data é o formato persistido no progress.json.
type data struct {
	Attempts []Attempt `json:"attempts"`
}

// Store mantém o progresso em memória e sincroniza com o arquivo em disco.
type Store struct {
	path string
	data data
}

// DefaultPath retorna o caminho padrão do arquivo de progresso, dentro do
// diretório home do usuário, para funcionar independente do diretório atual.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".eng-front-question", "progress.json"), nil
}

// Load carrega o store a partir do caminho padrão, criando o arquivo/pasta
// se ainda não existirem.
func Load() (*Store, error) {
	path, err := DefaultPath()
	if err != nil {
		return nil, err
	}
	return LoadFrom(path)
}

// LoadFrom carrega o store a partir de um caminho específico.
func LoadFrom(path string) (*Store, error) {
	s := &Store{path: path}

	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if mkErr := os.MkdirAll(filepath.Dir(path), 0o755); mkErr != nil {
			return nil, mkErr
		}
		return s, s.save()
	}
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(raw, &s.data); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) save() error {
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.path, raw, 0o644)
}

// Path retorna o caminho do arquivo de progresso usado por este store.
func (s *Store) Path() string {
	return s.path
}

// Record grava uma nova tentativa de resposta e persiste no disco.
func (s *Store) Record(questionID, selected string, correct bool) error {
	s.data.Attempts = append(s.data.Attempts, Attempt{
		QuestionID: questionID,
		Selected:   selected,
		Correct:    correct,
		AnsweredAt: time.Now(),
	})
	return s.save()
}

// AllAttempts retorna todas as tentativas registradas, em ordem cronológica.
func (s *Store) AllAttempts() []Attempt {
	out := make([]Attempt, len(s.data.Attempts))
	copy(out, s.data.Attempts)
	return out
}

// LatestByQuestion retorna a tentativa mais recente de cada pergunta já respondida.
func (s *Store) LatestByQuestion() map[string]Attempt {
	latest := map[string]Attempt{}
	for _, a := range s.data.Attempts {
		cur, ok := latest[a.QuestionID]
		if !ok || a.AnsweredAt.After(cur.AnsweredAt) {
			latest[a.QuestionID] = a
		}
	}
	return latest
}

// LatestByQuestionSorted retorna as tentativas mais recentes, ordenadas da
// mais antiga para a mais recente (útil para telas de revisão).
func (s *Store) LatestByQuestionSorted() []Attempt {
	latest := s.LatestByQuestion()
	out := make([]Attempt, 0, len(latest))
	for _, a := range latest {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].AnsweredAt.Before(out[j].AnsweredAt)
	})
	return out
}

// HasAnswered indica se uma pergunta já possui alguma tentativa registrada.
func (s *Store) HasAnswered(questionID string) bool {
	_, ok := s.LatestByQuestion()[questionID]
	return ok
}

// DeleteQuestion remove todas as tentativas de uma pergunta específica.
func (s *Store) DeleteQuestion(questionID string) error {
	kept := s.data.Attempts[:0]
	for _, a := range s.data.Attempts {
		if a.QuestionID != questionID {
			kept = append(kept, a)
		}
	}
	s.data.Attempts = kept
	return s.save()
}

// ResetQuestions remove todas as tentativas de um conjunto de perguntas
// (usado para resetar por nível ou por tópico).
func (s *Store) ResetQuestions(questionIDs []string) error {
	toRemove := map[string]bool{}
	for _, id := range questionIDs {
		toRemove[id] = true
	}
	kept := s.data.Attempts[:0]
	for _, a := range s.data.Attempts {
		if !toRemove[a.QuestionID] {
			kept = append(kept, a)
		}
	}
	s.data.Attempts = kept
	return s.save()
}

// ResetAll apaga todo o progresso salvo.
func (s *Store) ResetAll() error {
	s.data.Attempts = nil
	return s.save()
}
