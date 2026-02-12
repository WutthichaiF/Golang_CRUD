package repository

import "Golang_CRUD/internal/models"

type UserRepository interface {
	Create(u models.User) (models.User, error)
	FindAll() ([]models.User, error)
	FindByID(id int) (models.User, bool, error)
	Update(id int, u models.User) (models.User, bool, error)
	Delete(id int) (bool, error)
}
