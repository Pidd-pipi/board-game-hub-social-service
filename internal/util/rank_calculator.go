package util

import "sort"

// RankEntry is a single row of the leaderboard.
type RankEntry struct {
	UserID    string  `json:"user_id"`
	Nickname  string  `json:"nickname"`
	Total     int     `json:"total"`
	Wins      int     `json:"wins"`
	WinRate   float64 `json:"win_rate"`
	RankLevel string  `json:"rank_level"`
}

// PopularGame aggregates match counts per board game.
type PopularGame struct {
	BoardGameID   string `json:"board_game_id"`
	BoardGameName string `json:"board_game_name"`
	MatchCount    int    `json:"match_count"`
}

// RankResult is the computed leaderboard payload.
type RankResult struct {
	Ranking      []RankEntry   `json:"ranking"`
	PopularGames []PopularGame `json:"popular_games"`
}

// BuildRanking computes win rates and sorts entries descending by wins.
func BuildRanking(stats map[string]*PlayerStat) []RankEntry {
	entries := make([]RankEntry, 0, len(stats))
	for userID, s := range stats {
		rate := 0.0
		if s.Total > 0 {
			rate = float64(s.Wins) / float64(s.Total)
		}
		entries = append(entries, RankEntry{
			UserID:    userID,
			Nickname:  s.Nickname,
			Total:     s.Total,
			Wins:      s.Wins,
			WinRate:   round2(rate),
			RankLevel: RankLevelText(rate),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Wins != entries[j].Wins {
			return entries[i].Wins > entries[j].Wins
		}
		return entries[i].WinRate > entries[j].WinRate
	})
	return entries
}

// BuildPopularGames aggregates match counts per board game and sorts descending.
func BuildPopularGames(stats map[string]*GameStat) []PopularGame {
	games := make([]PopularGame, 0, len(stats))
	for gameID, s := range stats {
		games = append(games, PopularGame{BoardGameID: gameID, BoardGameName: s.Name, MatchCount: s.Count})
	}
	sort.Slice(games, func(i, j int) bool { return games[i].MatchCount > games[j].MatchCount })
	return games
}

// PlayerStat is intermediate aggregation for one player.
type PlayerStat struct {
	Nickname string
	Total    int
	Wins     int
}

// GameStat is intermediate aggregation for one board game.
type GameStat struct {
	Name  string
	Count int
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
