package entity

type User struct {
	ID          int    `json:"id"`
	Fullname    string `json:"fullname"`
	Email       string `json:"email"`
	Password    string `json:"password,omitempty"`
	DateCreated string `json:"date_created"`
	DateUpdated string `json:"date_updated"`
	Status      string `json:"status"`
}
