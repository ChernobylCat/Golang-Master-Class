package database

import (
	"fira.itohgero.com/entities"
	"gorm.io/gorm"
)

func Migration(connection *gorm.DB) error {
	err := connection.AutoMigrate(
		&entities.File{},
		&entities.User{},
	)
	if err != nil {
		return err
	}
	return nil
}
