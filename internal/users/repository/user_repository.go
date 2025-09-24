package repository

import (
	"sync"

	"github.com/google/uuid"
	"github.com/mauvalente/go-crud-mvc/internal/users/models"
)

type UserRepository struct {
	db map[id]*user
	mu sync.RWMutex
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		db: make(map[id]*user),
	}
}

func (us *UserRepository) Insert(firstName, lastName, biography string) *models.UserTransfer {
	us.mu.Lock()
	defer us.mu.Unlock()

	raw := uuid.New()

	user := &user{
		FirstName: firstName,
		LastName:  lastName,
		biography: biography,
	}

	myId := id(raw)

	us.db[myId] = user

	ut := &models.UserTransfer{
		ID:        raw,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Biography: user.biography,
	}

	return ut
}

func (us *UserRepository) FindAll() []*models.UserTransfer {
	if len(us.db) == 0 {
		return []*models.UserTransfer{}
	}
	users := []*models.UserTransfer{}

	for id, user := range us.db {

		raw := uuid.UUID(id)
		users = append(users, &models.UserTransfer{
			ID:        raw,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Biography: user.biography,
		})
	}
	return users
}

func (ur *UserRepository) FindById(idUUID uuid.UUID) *models.UserTransfer {

	idRaw := id(idUUID)

	user, ok := ur.db[idRaw]
	if !ok {
		return nil
	}

	return &models.UserTransfer{
		ID:        idUUID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Biography: user.biography,
	}

}

func (ur *UserRepository) Update(idUUID uuid.UUID, user models.UserTransfer) *models.UserTransfer {
	idRaw := id(idUUID)
	userdb, ok := ur.db[idRaw]
	if !ok {
		return nil
	}

	userdb.biography = user.Biography
	userdb.FirstName = user.FirstName
	userdb.LastName = user.LastName

	ur.db[idRaw] = userdb

	return &user
}

func (ur *UserRepository) Delete(idUUID uuid.UUID) *models.UserTransfer {
	idRaw := id(idUUID)
	userdb, ok := ur.db[idRaw]
	if !ok {
		return nil
	}

	delete(ur.db, idRaw)
	return &models.UserTransfer{
		ID:        idUUID,
		FirstName: userdb.FirstName,
		LastName:  userdb.LastName,
		Biography: userdb.biography,
	}
}
