package models

import "github.com/google/uuid"

type UserTransfer struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Biography string    `json:"biography"`
}

type UserRepository interface {
	FindAll() []*UserTransfer
	FindById(id uuid.UUID) *UserTransfer
	Insert(firstName, lastName, biography string) *UserTransfer
	Update(id uuid.UUID, user UserTransfer) *UserTransfer
	Delete(id uuid.UUID) *UserTransfer
}
