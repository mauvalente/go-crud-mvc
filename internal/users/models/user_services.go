package models

import "github.com/google/uuid"

type User struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Biography string    `json:"biography"`
}

type UserSerice interface {
	CreateUser()
	GetUser(id int64) (User, error)
	GetUsers() ([]User, error)
	GetAllUsers() ([]User, error)
	UpdateUser(user User) (User, error)
	DeleteUser(id int64)
}
