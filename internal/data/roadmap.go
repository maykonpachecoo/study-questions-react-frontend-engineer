// Package data contém o banco de perguntas do roadmap e os metadados de
// níveis/tópicos usados para navegar por ele.
package data

import "eng-front-question/internal/model"

// AllQuestions retorna todas as perguntas do roadmap, na ordem: Júnior, Pleno, Sênior.
func AllQuestions() []model.Question {
	all := make([]model.Question, 0, len(juniorQuestions)+len(plenoQuestions)+len(seniorQuestions))
	all = append(all, juniorQuestions...)
	all = append(all, plenoQuestions...)
	all = append(all, seniorQuestions...)
	return all
}

// QuestionsByLevel retorna as perguntas de um nível específico.
func QuestionsByLevel(level model.Level) []model.Question {
	switch level {
	case model.LevelJunior:
		return juniorQuestions
	case model.LevelPleno:
		return plenoQuestions
	case model.LevelSenior:
		return seniorQuestions
	default:
		return nil
	}
}

// QuestionByID busca uma pergunta pelo ID em todo o roadmap.
func QuestionByID(id string) (model.Question, bool) {
	for _, q := range AllQuestions() {
		if q.ID == id {
			return q, true
		}
	}
	return model.Question{}, false
}

// TopicsByLevel retorna os tópicos de um nível, na ordem em que aparecem
// pela primeira vez no banco de perguntas.
func TopicsByLevel(level model.Level) []string {
	seen := map[string]bool{}
	var topics []string
	for _, q := range QuestionsByLevel(level) {
		if !seen[q.Topic] {
			seen[q.Topic] = true
			topics = append(topics, q.Topic)
		}
	}
	return topics
}

// QuestionsByLevelAndTopic filtra as perguntas de um nível por tópico.
func QuestionsByLevelAndTopic(level model.Level, topic string) []model.Question {
	var out []model.Question
	for _, q := range QuestionsByLevel(level) {
		if q.Topic == topic {
			out = append(out, q)
		}
	}
	return out
}
