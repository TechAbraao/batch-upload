package internal

type Users struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type ResponseErrorsBatch struct {
	Index int    `json:"index"`
	Reason string `json:"reason"`
}