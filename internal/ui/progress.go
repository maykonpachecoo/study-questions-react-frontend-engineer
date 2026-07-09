package ui

import (
	"fmt"

	"eng-front-question/internal/data"
	"eng-front-question/internal/model"
	"eng-front-question/internal/store"
)

// showProgress imprime uma árvore nível -> tópico com contagem de acertos.
func showProgress(s *store.Store) {
	latest := s.LatestByQuestion()

	fmt.Println()
	fmt.Println("==============================")
	fmt.Println(" Seu progresso")
	fmt.Println("==============================")

	totalCorrect, totalCount := 0, 0
	for _, level := range model.Levels() {
		fmt.Println()
		fmt.Printf("%s\n", model.LevelLabel(level))

		levelCorrect, levelCount := 0, 0
		for _, topic := range data.TopicsByLevel(level) {
			qs := data.QuestionsByLevelAndTopic(level, topic)
			correct, answered := 0, 0
			for _, q := range qs {
				if a, ok := latest[q.ID]; ok {
					answered++
					if a.Correct {
						correct++
					}
				}
			}

			icon := "⬜"
			switch {
			case len(qs) > 0 && answered == len(qs) && correct == len(qs):
				icon = "✅"
			case len(qs) > 0 && answered == len(qs):
				icon = "🔶"
			case answered > 0:
				icon = "🔷"
			}

			fmt.Printf("  %s %-30s %d/%d corretas (%d respondidas)\n", icon, topic, correct, len(qs), answered)
			levelCorrect += correct
			levelCount += len(qs)
		}

		fmt.Printf("  -> %d/%d corretas no nível (%s)\n", levelCorrect, levelCount, percentLabel(levelCorrect, levelCount))
		totalCorrect += levelCorrect
		totalCount += levelCount
	}

	fmt.Println()
	fmt.Printf("Progresso geral: %d/%d corretas (%s)\n", totalCorrect, totalCount, percentLabel(totalCorrect, totalCount))
}

func percentLabel(correct, total int) string {
	if total == 0 {
		return "0%"
	}
	pct := float64(correct) / float64(total) * 100
	return fmt.Sprintf("%.0f%%", pct)
}
