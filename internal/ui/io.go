package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"eng-front-question/internal/model"
)

// prompt exibe um rótulo e lê uma linha do scanner. Se a entrada padrão
// fechar (EOF, ex: Ctrl-D ou pipe encerrado), encerra o programa de forma
// limpa em vez de deixar os laços de validação girando para sempre.
func prompt(scanner *bufio.Scanner, label string) string {
	fmt.Print(label)
	if !scanner.Scan() {
		fmt.Println()
		fmt.Println("Entrada encerrada. Até a próxima!")
		os.Exit(0)
	}
	return strings.TrimSpace(scanner.Text())
}

// promptOption pede repetidamente até o usuário digitar a/b/c/d ou "sair".
func promptOption(scanner *bufio.Scanner, label string) string {
	for {
		answer := strings.ToLower(prompt(scanner, label))
		if answer == "sair" {
			return "sair"
		}
		for _, k := range model.OptionKeys {
			if answer == k {
				return answer
			}
		}
		fmt.Println("Resposta inválida. Digite a, b, c ou d (ou \"sair\" para voltar ao menu).")
	}
}

// confirm pede uma confirmação explícita (digitar "sim") antes de ações destrutivas.
func confirm(scanner *bufio.Scanner, label string) bool {
	answer := strings.ToLower(prompt(scanner, label))
	return answer == "sim" || answer == "s" || answer == "yes" || answer == "y"
}

// truncate corta uma string em no máximo max runes, adicionando reticências.
func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}
