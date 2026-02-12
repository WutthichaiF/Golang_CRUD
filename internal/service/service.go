package service

import (
	"Golang_CRUD/internal/models"
	"Golang_CRUD/internal/repository"
	"errors"
	"strings"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(u models.User) (models.User, error) {
	if strings.TrimSpace(u.Name) == "" {
		return models.User{}, errors.New("name is required")
	}
	if strings.TrimSpace(u.Email) == "" {
		return models.User{}, errors.New("email is required")
	}
	if strings.TrimSpace(u.Password) == "" {
		return models.User{}, errors.New("password is required")
	}
	return s.repo.Create(u)
}

func (s *UserService) GetUsers() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *UserService) GetUserByID(id int) (models.User, bool, error) {
	return s.repo.FindByID(id)
}

func (s *UserService) UpdateUser(id int, u models.User) (models.User, bool, error) {
	if strings.TrimSpace(u.Name) == "" {
		return models.User{}, false, errors.New("name is required")
	}
	if strings.TrimSpace(u.Email) == "" {
		return models.User{}, false, errors.New("email is required")
	}
	if strings.TrimSpace(u.Password) == "" {
		return models.User{}, false, errors.New("password is required")
	}
	return s.repo.Update(id, u)
}

func (s *UserService) DeleteUser(id int) (bool, error) {
	return s.repo.Delete(id)
}

//1
