package dto

// CreateBoardGameRequest is the payload for registering a board game.
type CreateBoardGameRequest struct {
	Name            string `json:"name" binding:"required,min=1,max=64"`
	Category        string `json:"category" binding:"required"`
	MinPlayers      int    `json:"min_players" binding:"required,gte=1"`
	MaxPlayers      int    `json:"max_players" binding:"required,gte=1"`
	DurationMinutes int    `json:"duration_minutes" binding:"required,gte=1"`
	Difficulty      string `json:"difficulty" binding:"required,oneof=easy medium hard"`
	Description     string `json:"description"`
	CoverURL        string `json:"cover_url"`
	Stock           int    `json:"stock" binding:"gte=0"`
}

// UpdateStockRequest is the inventory adjustment payload.
type UpdateStockRequest struct {
	Stock int `json:"stock" binding:"gte=0"`
}

// ListBoardGameQuery adds category filtering to pagination.
type ListBoardGameQuery struct {
	PageQuery
	Category   string `form:"category"`
	Difficulty string `form:"difficulty"`
	MinPlayers int    `form:"min_players"`
}
