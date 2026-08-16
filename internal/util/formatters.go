package util

import (
	"fmt"
	"time"

	"github.com/lp/boardgame-hub/internal/constants"
)

// FormatDateTime renders a time value using the shared display layout.
func FormatDateTime(t time.Time) string {
	return t.Format("2006-01-02 15:04")
}

// FormatDate renders a date-only display string.
func FormatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// FormatDurationMinutes renders a minute count as "XhYm" or "Ym".
func FormatDurationMinutes(minutes int) string {
	if minutes < 60 {
		return fmt.Sprintf("%d分钟", minutes)
	}
	return fmt.Sprintf("%d小时%d分钟", minutes/60, minutes%60)
}

// StatusText maps a game session status to its Chinese label.
func StatusText(status string) string {
	return constants.GameSessionStatusText(status)
}

// RoleText maps a user role to its Chinese label.
func RoleText(role string) string {
	return constants.UserRoleText(role)
}

// RankLevelText maps win-rate based rank levels to a Chinese grade label.
func RankLevelText(winRate float64) string {
	switch {
	case winRate >= 0.8:
		return "大师"
	case winRate >= 0.6:
		return "高手"
	case winRate >= 0.4:
		return "进阶"
	default:
		return "入门"
	}
}

// CategoryText maps a board game category to its Chinese label.
func CategoryText(category string) string {
	switch category {
	case constants.BoardGameCategoryStrategy:
		return "策略"
	case constants.BoardGameCategoryParty:
		return "聚会"
	case constants.BoardGameCategoryRPG:
		return "角色扮演"
	case constants.BoardGameCategoryCard:
		return "卡牌"
	default:
		return "策略"
	}
}
