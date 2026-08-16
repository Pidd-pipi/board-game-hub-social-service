package constants

// GameSessionStatus defines the group session state machine values shared with the frontend.
const (
	GameSessionStatusRecruiting = "recruiting"
	GameSessionStatusLocked     = "locked"
	GameSessionStatusCancelled  = "cancelled"
	GameSessionStatusCompleted  = "completed"
)

// GameSessionStatuses lists all valid game session statuses in flow order.
var GameSessionStatuses = []string{
	GameSessionStatusRecruiting,
	GameSessionStatusLocked,
	GameSessionStatusCancelled,
	GameSessionStatusCompleted,
}

// IsGameSessionStatus reports whether the given status is valid.
func IsGameSessionStatus(s string) bool {
	for _, v := range GameSessionStatuses {
		if v == s {
			return true
		}
	}
	return false
}

// GameSessionStatusText returns the Chinese display text for a session status.
func GameSessionStatusText(s string) string {
	switch s {
	case GameSessionStatusRecruiting:
		return "招募中"
	case GameSessionStatusLocked:
		return "已锁定"
	case GameSessionStatusCancelled:
		return "已取消"
	case GameSessionStatusCompleted:
		return "已结束"
	default:
		return "未知"
	}
}
