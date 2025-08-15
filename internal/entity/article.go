package entity

type Article struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	DateCreated string `json:"date_created"`
	DateUpdated string `json:"date_updated"`
}
