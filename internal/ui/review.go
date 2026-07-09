package ui

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"eng-front-question/internal/data"
	"eng-front-question/internal/model"
	"eng-front-question/internal/store"
)

// runReview lista as perguntas já respondidas (mais recentes primeiro) e
// permite abrir os detalhes de uma delas.
func runReview(scanner *bufio.Scanner, s *store.Store) {
	for {
		attempts := s.LatestByQuestionSorted()
		if len(attempts) == 0 {
			fmt.Println()
			fmt.Println("Você ainda não respondeu nenhuma pergunta.")
			return
		}

		fmt.Println()
		fmt.Println("==============================")
		fmt.Println(" Revisar respostas")
		fmt.Println("==============================")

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

		choiceStr := prompt(scanner, "Escolha uma pergunta para ver detalhes: ")
		if choiceStr == "0" || choiceStr == "" {
			return
		}
		idx, err := strconv.Atoi(choiceStr)
		if err != nil || idx < 1 || idx > len(list) {
			fmt.Println("Opção inválida.")
			continue
		}

		showAnswerDetail(scanner, s, list[idx-1])
	}
}

func showAnswerDetail(scanner *bufio.Scanner, s *store.Store, q model.Question) {
	a, ok := s.LatestByQuestion()[q.ID]
	if !ok {
		return
	}

	fmt.Println()
	fmt.Printf("[%s / %s]\n", model.LevelLabel(q.Level), q.Topic)
	fmt.Println(q.Prompt)
	fmt.Println()

	for _, k := range model.OptionKeys {
		marker := "   "
		switch {
		case k == a.Selected && k == q.Correct:
			marker = "✅ "
		case k == a.Selected:
			marker = "❌ "
		case k == q.Correct:
			marker = "✔️  "
		}
		fmt.Printf("%s%s) %s\n", marker, strings.ToUpper(k), q.Options[k])
	}

	fmt.Println()
	fmt.Printf("Sua resposta: %s | Resposta certa: %s\n", strings.ToUpper(a.Selected), strings.ToUpper(q.Correct))
	fmt.Println("Resumo:")
	fmt.Println(q.Explanation)
	if q.Reference != "" {
		fmt.Println()
		fmt.Println("Para estudar mais:", q.Reference)
	}
	fmt.Printf("Respondido em: %s\n", a.AnsweredAt.Local().Format("02/01/2006 15:04"))

	prompt(scanner, "\n(Enter para voltar à lista) ")
}
