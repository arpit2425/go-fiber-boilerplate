package service

import (
	"fmt"
	"server/internal/models"
)

type UserService struct{}

func NewUserService() *UserService {
	return &UserService{}
}

func (s *UserService) GetUser(id string) (*models.User, error) {
	// mock data for now
	fmt.Println("from service")
	return &models.User{
		ID:   id,
		Name: "Arpit",
	}, nil
}
