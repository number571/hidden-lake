package main

import "github.com/charmbracelet/lipgloss"

var (
	colorPureWhite   = lipgloss.Color("#E8E6E1") // Выбеленный пергамент (активная рамка, курсор)
	colorLightGray   = lipgloss.Color("#CFCBC2") // Светлый известняк (имена друзей, заголовки)
	colorSilver      = lipgloss.Color("#A39E93") // Мягкий грифель (выбранные элементы, узел)
	colorWhiteSmoke  = lipgloss.Color("#F2F0EC") // Слоновая кость (ссылки, файлы)
	colorDarkBorder  = lipgloss.Color("#2E2D2B") // Тёмный графитово-грифельный (неактивная рамка)
	colorNeutralGray = lipgloss.Color("#7A766E") // Спокойный пепельный (обычный текст списка)
	colorCharcoal    = lipgloss.Color("#524F49") // Глубокий уголь (подсказки)
	colorMidGray     = lipgloss.Color("#9E9A90") // Приглушённый серый (логи и предупреждения)
)
