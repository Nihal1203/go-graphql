package repository

import (
	"go-graphql/config"
	"go-graphql/models"
)

func GetUsers() ([]models.User, error) {
	var users []models.User

	err := config.DB.Find(&users).Error
	return users, err
}

func CreateUser(user *models.User) error {
	return config.DB.Create(user).Error
}
