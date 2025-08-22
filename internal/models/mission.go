package models

type Mission struct {
	ID        int64    `json:"id" gorm:"primary_key"`
	CatID     *int64   `json:"-"`
	Cat       *Cat     `json:"cat" gorm:"constraint:OnDelete:CASCADE;"`
	Completed bool     `json:"completed"`
	Targets   []Target `gorm:"many2many:mission_targets;constraint:OnDelete:CASCADE;"`
}
