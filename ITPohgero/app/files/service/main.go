package service

import (
	"fira.itohgero.com/database"
	"fira.itohgero.com/entities"
)

func SaveFile(title, path, category string) error {
	model := entities.File{
		Title:    title,
		Path:     path,
		Category: category,
	}
	err := database.DB.Create(&model).Error
	if err != nil {
		return err
	}
	return nil
}
