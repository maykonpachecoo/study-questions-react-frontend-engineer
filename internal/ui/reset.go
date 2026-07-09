package ui

import (
	"bufio"
	"fmt"
	"strconv"

	"eng-front-question/internal/data"
	"eng-front-question/internal/model"
	"eng-front-question/internal/store"
)

// runReset mostra o submenu de reset e executa a ação escolhida, sempre
// pedindo confirmação explícita antes de apagar qualquer coisa.
func runReset(scanner *bufio.Scanner, s *store.Store) {
	fmt.Println()
	fmt.Println("==============================")
	fmt.Println(" Resetar progresso")
	fmt.Println("==============================")
	fmt.Println("1) Resetar tudo")
	fmt.Println("2) Resetar um nível")
	fmt.Println("3) Resetar um tópico")
	fmt.Println("4) Remover uma resposta específica")
	fmt.Println("5) Voltar")

	choice := prompt(scanner, "Escolha uma opção: ")
	switch choice {
	case "1":
		resetAll(scanner, s)
	case "2":
		resetLevel(scanner, s)
	case "3":
		resetTopic(scanner, s)
	case "4":
		resetOneQuestion(scanner, s)
	default:
		return
	}
}

func resetAll(scanner *bufio.Scanner, s *store.Store) {
	if !confirm(scanner, "Isso vai apagar TODO o seu progresso. Digite \"sim\" para confirmar: ") {
		fmt.Println("Operação cancelada.")
		return
	}
	if err := s.ResetAll(); err != nil {
		fmt.Println("Erro ao resetar:", err)
		return
	}
	fmt.Println("Progresso apagado com sucesso.")
}

func resetLevel(scanner *bufio.Scanner, s *store.Store) {
	level, ok := chooseLevelScope(scanner)
	if !ok || level == "" {
		return
	}
	qs := data.QuestionsByLevel(model.Level(level))
	label := fmt.Sprintf("Isso vai apagar seu progresso do nível %s. Digite \"sim\" para confirmar: ", model.LevelLabel(model.Level(level)))
	if !confirm(scanner, label) {
		fmt.Println("Operação cancelada.")
		return
	}
	if err := s.ResetQuestions(questionIDs(qs)); err != nil {
		fmt.Println("Erro ao resetar:", err)
		return
	}
	fmt.Println("Progresso do nível resetado com sucesso.")
}

func resetTopic(scanner *bufio.Scanner, s *store.Store) {
	level, ok := chooseLevelScope(scanner)
	if !ok || level == "" {
		fmt.Println("Escolha um nível específico para resetar por tópico.")
		return
	}
	topics := data.TopicsByLevel(model.Level(level))
	fmt.Println()
	fmt.Println("Tópicos disponíveis:")
	for i, t := range topics {
		fmt.Printf("%2d) %s\n", i+1, t)
	}
	fmt.Println(" 0) Voltar")

	choiceStr := prompt(scanner, "Escolha um tópico: ")
	if choiceStr == "0" || choiceStr == "" {
		return
	}
	idx, err := strconv.Atoi(choiceStr)
	if err != nil || idx < 1 || idx > len(topics) {
		fmt.Println("Opção inválida.")
		return
	}
	topic := topics[idx-1]
	qs := data.QuestionsByLevelAndTopic(model.Level(level), topic)

	label := fmt.Sprintf("Isso vai apagar seu progresso em \"%s\" (%s). Digite \"sim\" para confirmar: ", topic, model.LevelLabel(model.Level(level)))
	if !confirm(scanner, label) {
		fmt.Println("Operação cancelada.")
		return
	}
	if err := s.ResetQuestions(questionIDs(qs)); err != nil {
		fmt.Println("Erro ao resetar:", err)
		return
	}
	fmt.Println("Progresso do tópico resetado com sucesso.")
}

func resetOneQuestion(scanner *bufio.Scanner, s *store.Store) {
	attempts := s.LatestByQuestionSorted()
	if len(attempts) == 0 {
		fmt.Println()
		fmt.Println("Você ainda não respondeu nenhuma pergunta.")
		return
	}

	fmt.Println()
	fmt.Println("Perguntas já respondidas:")
	list := make([]model.Question, 0, len(attempts))
	for i := len(attempts) - 1; i >= 0; i-- {
		a := attempts[i]
		q, ok := data.QuestionByID(a.QuestionID)
		if !ok {
			continue
		}
		list = append(list, q)
		icon := "❌"
		if a.Correct {
			icon = "✅"
		}
		fmt.Printf("%2d) %s [%s / %s] %s\n", len(list), icon, model.LevelLabel(q.Level), q.Topic, truncate(q.Prompt, 60))
	}
	fmt.Println(" 0) Voltar")

	choiceStr := prompt(scanner, "Escolha a pergunta para remover a resposta: ")
	if choiceStr == "0" || choiceStr == "" {
		return
	}
	idx, err := strconv.Atoi(choiceStr)
	if err != nil || idx < 1 || idx > len(list) {
		fmt.Println("Opção inválida.")
		return
	}
	q := list[idx-1]

	if !confirm(scanner, "Digite \"sim\" para confirmar a remoção dessa resposta: ") {
		fmt.Println("Operação cancelada.")
		return
	}
	if err := s.DeleteQuestion(q.ID); err != nil {
		fmt.Println("Erro ao remover:", err)
		return
	}
	fmt.Println("Resposta removida com sucesso.")
}

func questionIDs(qs []model.Question) []string {
	ids := make([]string, len(qs))
	for i, q := range qs {
		ids[i] = q.ID
	}
	return ids
}
