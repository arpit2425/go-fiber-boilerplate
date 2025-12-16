package service

import (
	"context"

	"server/internal/models"
	"server/internal/repo"
)

type UserService struct {
	repo *repo.UserRepo
}

func NewUserService(r *repo.UserRepo) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) GetUser(ctx context.Context, id string) (*models.User, error) {
	return s.repo.FindByID(ctx, id)
}
func (s *UserService) GetUsers(
	ctx context.Context,
	filter *repo.UserFilter,
	limit int64,
	offset int64,
) ([]models.User, error) {
	return s.repo.FindAll(ctx, filter, limit, offset)
}

func (s *UserService) CreateUser(
	ctx context.Context,
	user *models.User,
) (*models.User, error) {
	return s.repo.Create(ctx, user)
}
