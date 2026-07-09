// Package ui implementa o menu de terminal do app: iniciar/continuar o
// quiz, ver progresso, revisar respostas e resetar dados.
package ui

import (
	"bufio"
	"fmt"
	"os"

	"eng-front-question/internal/store"
)

// Run inicia o loop do menu principal até o usuário sair.
func Run(s *store.Store) {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 64*1024)

	printWelcome(s)

	for {
		fmt.Println()
		fmt.Println("==============================")
		fmt.Println(" Menu principal")
		fmt.Println("==============================")
		fmt.Println("1) Continuar estudando")
		fmt.Println("2) Ver meu progresso")
		fmt.Println("3) Revisar respostas")
		fmt.Println("4) Resetar progresso")
		fmt.Println("5) Sair")

		choice := prompt(scanner, "Escolha uma opção: ")
		switch choice {
		case "1":
			runQuiz(scanner, s)
		case "2":
			showProgress(s)
		case "3":
			runReview(scanner, s)
		case "4":
			runReset(scanner, s)
		case "5", "sair", "q":
			fmt.Println()
			fmt.Println("Até a próxima! Continue estudando e você vai chegar lá. 🚀")
			return
		default:
			fmt.Println("Opção inválida, tente novamente.")
		}
	}
}

func printWelcome(s *store.Store) {
	fmt.Println("==============================================")
	fmt.Println(" Trilha React — de Júnior a Sênior")
	fmt.Println("==============================================")
	fmt.Printf("Seu progresso é salvo em: %s\n", s.Path())
}
