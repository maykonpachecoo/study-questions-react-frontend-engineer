// Comando eng-front: quiz de terminal para treinar e evoluir de
// desenvolvedor frontend Júnior a Sênior, com foco em React/Next.js.
package main

import (
	"fmt"
	"os"

	"eng-front-question/internal/store"
	"eng-front-question/internal/ui"
)

func main() {
	s, err := store.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Não foi possível carregar/criar o arquivo de progresso:", err)
		os.Exit(1)
	}

	ui.Run(s)
}
