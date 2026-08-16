package util

import "testing"

func TestBuildRanking(t *testing.T) {
	stats := map[string]*PlayerStat{
		"u1": {Nickname: "甲", Total: 4, Wins: 3},
		"u2": {Nickname: "乙", Total: 2, Wins: 1},
	}
	ranking := BuildRanking(stats)
	tests := []struct {
		index int
		user  string
		wins  int
	}{
		{index: 0, user: "u1", wins: 3},
		{index: 1, user: "u2", wins: 1},
	}
	for _, tt := range tests {
		if ranking[tt.index].UserID != tt.user || ranking[tt.index].Wins != tt.wins {
			t.Fatalf("rank[%d] = %+v, want user=%s wins=%d", tt.index, ranking[tt.index], tt.user, tt.wins)
		}
	}
	if ranking[0].WinRate != 0.75 {
		t.Fatalf("expected win rate 0.75, got %f", ranking[0].WinRate)
	}
}

func TestBuildPopularGames(t *testing.T) {
	stats := map[string]*GameStat{
		"g1": {Name: "狼人杀", Count: 5},
		"g2": {Name: "三国杀", Count: 2},
	}
	games := BuildPopularGames(stats)
	if games[0].BoardGameID != "g1" || games[0].MatchCount != 5 {
		t.Fatalf("unexpected top game: %+v", games[0])
	}
}

func TestRankLevelText(t *testing.T) {
	tests := []struct {
		rate float64
		want string
	}{
		{rate: 0.9, want: "大师"},
		{rate: 0.7, want: "高手"},
		{rate: 0.5, want: "进阶"},
		{rate: 0.2, want: "入门"},
	}
	for _, tt := range tests {
		if got := RankLevelText(tt.rate); got != tt.want {
			t.Fatalf("RankLevelText(%f) = %s, want %s", tt.rate, got, tt.want)
		}
	}
}
