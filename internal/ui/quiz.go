package ui

import (
	"bufio"
	"fmt"
	"strings"

	"eng-front-question/internal/data"
	"eng-front-question/internal/model"
	"eng-front-question/internal/store"
)

// runQuiz conduz o fluxo de escolher escopo/modo e responder perguntas.
func runQuiz(scanner *bufio.Scanner, s *store.Store) {
	level, ok := chooseLevelScope(scanner)
	if !ok {
		return
	}

	var pool []model.Question
	if level == "" {
		pool = data.AllQuestions()
	} else {
		pool = data.QuestionsByLevel(model.Level(level))
	}

	fmt.Println()
	fmt.Println("Modo de estudo:")
	fmt.Println("1) Próximas perguntas não respondidas")
	fmt.Println("2) Praticar só as que eu errei")
	fmt.Println("3) Voltar")
	mode := prompt(scanner, "Escolha: ")

	latest := s.LatestByQuestion()
	var queue []model.Question
	switch mode {
	case "1":
		for _, q := range pool {
			if _, answered := latest[q.ID]; !answered {
				queue = append(queue, q)
			}
		}
		if len(queue) == 0 {
			fmt.Println()
			fmt.Println("Você já respondeu todas as perguntas desse escopo!")
			fmt.Println("Tente o modo \"praticar as que errei\" ou resete esse escopo para refazer do zero.")
			return
		}
	case "2":
		for _, q := range pool {
			if a, answered := latest[q.ID]; answered && !a.Correct {
				queue = append(queue, q)
			}
		}
		if len(queue) == 0 {
			fmt.Println()
			fmt.Println("Nenhuma pergunta errada nesse escopo. 🎉")
			return
		}
	default:
		return
	}

	askQuestions(scanner, s, queue)
}

func chooseLevelScope(scanner *bufio.Scanner) (string, bool) {
	fmt.Println()
	fmt.Println("Escolha o escopo:")
	fmt.Println("1) Júnior")
	fmt.Println("2) Pleno")
	fmt.Println("3) Sênior")
	fmt.Println("4) Todos os níveis")
	fmt.Println("5) Voltar")
	choice := prompt(scanner, "Escolha: ")
	switch choice {
	case "1":
		return string(model.LevelJunior), true
	case "2":
		return string(model.LevelPleno), true
	case "3":
		return string(model.LevelSenior), true
	case "4":
		return "", true
	default:
		return "", false
	}
}

// askQuestions percorre a fila de perguntas, grava as respostas e mostra feedback.
func askQuestions(scanner *bufio.Scanner, s *store.Store, queue []model.Question) {
	for i, q := range queue {
		fmt.Println()
		fmt.Printf("Pergunta %d/%d — [%s / %s]\n", i+1, len(queue), model.LevelLabel(q.Level), q.Topic)
		fmt.Println(q.Prompt)
		fmt.Println()
		for _, k := range model.OptionKeys {
			fmt.Printf("  %s) %s\n", strings.ToUpper(k), q.Options[k])
		}
		fmt.Println()

		answer := promptOption(scanner, "Sua resposta (a/b/c/d, ou \"sair\" para voltar ao menu): ")
		if answer == "sair" {
			return
		}

		correct := answer == q.Correct
		if err := s.Record(q.ID, answer, correct); err != nil {
			fmt.Println("Não consegui salvar sua resposta:", err)
		}

		fmt.Println()
		if correct {
			fmt.Println("✅ Correto!")
		} else {
			fmt.Printf("❌ Errado — a resposta certa era %s) %s\n", strings.ToUpper(q.Correct), q.Options[q.Correct])
		}
		fmt.Println()
		fmt.Println("Resumo:")
		fmt.Println(q.Explanation)
		if q.Reference != "" {
			fmt.Println()
			fmt.Println("Para estudar mais:", q.Reference)
		}

		prompt(scanner, "\n(Enter para continuar) ")
	}

	fmt.Println()
	fmt.Println("Fim das perguntas desse bloco! Volte ao menu para ver seu progresso.")
}
