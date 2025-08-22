package models

type Target struct {
	ID        int64  `json:"id" gorm:"primary_key"`
	Name      string `json:"name"`
	Country   string `json:"country"`
	Notes     string `json:"notes"`
	Completed bool   `json:"completed"`
}
