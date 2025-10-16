package models

import "gorm.io/gorm"

type Books struct {
	gorm.Model
	ID        uint   `gorm:"primarykey;autoIncrement" json:"id"`
	Author    string `json:"author"`
	Title     string `json:"title"`
	Publisher string `json:"publisher"`
}

func MigrateBooks(db *gorm.DB) error {
	err := db.AutoMigrate(&Books{})
	if err != nil {
		return err
	}
	return nil
}
