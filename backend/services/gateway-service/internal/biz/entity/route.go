package entity

type Route struct {
	ID        int64  `json:"id"`
	Path      string `json:"path"`
	Method    string `json:"method"`
	Target    string `json:"target"`
	Enabled   bool   `json:"enabled"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
	DeletedAt int64  `json:"deleted_at"`
}
