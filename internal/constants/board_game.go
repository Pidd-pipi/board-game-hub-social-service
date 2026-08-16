// Package constants centralizes business constants for the boardgame-hub backend.
package constants

// BoardGameCategory defines the board game category enum values shared with the frontend.
const (
	BoardGameCategoryStrategy = "strategy"
	BoardGameCategoryParty    = "party"
	BoardGameCategoryRPG      = "rpg"
	BoardGameCategoryCard     = "card"
)

// BoardGameCategories lists all valid board game categories.
var BoardGameCategories = []string{
	BoardGameCategoryStrategy,
	BoardGameCategoryParty,
	BoardGameCategoryRPG,
	BoardGameCategoryCard,
}

// IsBoardGameCategory reports whether the given category is valid.
func IsBoardGameCategory(c string) bool {
	for _, v := range BoardGameCategories {
		if v == c {
			return true
		}
	}
	return false
}

// DifficultyLevel defines board game difficulty levels.
const (
	DifficultyEasy   = "easy"
	DifficultyMedium = "medium"
	DifficultyHard   = "hard"
)

// BoardGameCategoryText returns the Chinese display text for a category.
func BoardGameCategoryText(c string) string {
	switch c {
	case BoardGameCategoryStrategy:
		return "策略"
	case BoardGameCategoryParty:
		return "聚会"
	case BoardGameCategoryRPG:
		return "角色扮演"
	case BoardGameCategoryCard:
		return "卡牌"
	default:
		return "未知"
	}
}

// DifficultyText returns the Chinese display text for a difficulty level.
func DifficultyText(d string) string {
	switch d {
	case DifficultyEasy:
		return "简单"
	case DifficultyMedium:
		return "中等"
	case DifficultyHard:
		return "困难"
	default:
		return "未知"
	}
}
