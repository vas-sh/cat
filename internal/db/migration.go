package db

import (
	"github.com/vas-sh/cat/internal/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(models.Cat{}, models.Mission{}, models.Target{})
	if err != nil {
		return err
	}
	return db.Exec(`
	CREATE UNIQUE INDEX IF NOT EXISTS mission_targets_index
	ON mission_targets (mission_id, target_id);
`).Error
}
