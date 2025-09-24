package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/mauvalente/go-crud-mvc/internal/users/models"
)

type UserService struct {
	userRepository models.UserRepository
}

func NewUserService(userRepository models.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (us UserService) CreateUser(user models.UserTransfer) (*models.UserTransfer, error) {
	userdb := us.userRepository.Insert(user.FirstName, user.LastName, user.Biography)
	if userdb == nil {
		return nil, errors.New("user not found")
	}
	return userdb, nil
}

func (us UserService) GetUser(id uuid.UUID) (*models.UserTransfer, error) {

	user := us.userRepository.FindById(id)

	if user == nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}
func (us UserService) GetUsers() ([]*models.UserTransfer, error) {

	users := us.userRepository.FindAll()
	if users == nil {
		return nil, errors.New("user not found")
	}
	return users, nil

}

func (us UserService) UpdateUser(user models.UserTransfer) (*models.UserTransfer, error) {
	userdb := us.userRepository.Update(user.ID, user)
	if userdb == nil {
		return nil, errors.New("could not update user")
	}
	return userdb, nil

}
func (us UserService) DeleteUser(id uuid.UUID) (*models.UserTransfer, error) {
	userdb := us.userRepository.Delete(id)
	if userdb == nil {
		return nil, errors.New("could not delete user")
	}
	return userdb, nil
}
