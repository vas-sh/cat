package models

type Cat struct {
	ID                int64   `json:"id" gorm:"primary_key"`
	Name              string  `json:"name"`
	YearsOfExperience int     `json:"yearsOfExperience"`
	Breed             string  `json:"breed"`
	Salary            float32 `json:"salary"`
}
