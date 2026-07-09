package model

// Level identifica o estágio de carreira de uma pergunta no roadmap.
type Level string

const (
	LevelJunior Level = "junior"
	LevelPleno  Level = "pleno"
	LevelSenior Level = "senior"
)

// Levels retorna todos os níveis, na ordem de progressão.
func Levels() []Level {
	return []Level{LevelJunior, LevelPleno, LevelSenior}
}

// LevelLabel retorna o nome amigável em português de um nível.
func LevelLabel(l Level) string {
	switch l {
	case LevelJunior:
		return "Júnior"
	case LevelPleno:
		return "Pleno"
	case LevelSenior:
		return "Sênior"
	default:
		return string(l)
	}
}

// Question é uma pergunta de múltipla escolha (A-D) do banco de estudo.
type Question struct {
	ID          string
	Level       Level
	Topic       string
	Prompt      string
	Options     map[string]string // chaves: "a", "b", "c", "d"
	Correct     string            // "a" | "b" | "c" | "d"
	Explanation string
	Reference   string // onde estudar o assunto a fundo (doc oficial, MDN, artigo, etc.)
}

// OptionKeys é a ordem fixa em que as alternativas devem ser exibidas.
var OptionKeys = []string{"a", "b", "c", "d"}
