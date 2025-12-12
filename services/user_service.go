package services

import (
	"errors"
	"go-microservice/models"
	"sync"
)

type UserService struct {
	users map[int]*models.User
	mutex sync.RWMutex
	nextID int
}

func NewUserService() *UserService {
	return &UserService{
		users:  make(map[int]*models.User),
		nextID: 1,
	}
}

func (s *UserService) GetAll() []models.User {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	users := make([]models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, *user)
	}
	return users
}

func (s *UserService) GetByID(id int) (*models.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) Create(user models.User) *models.User {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	user.ID = s.nextID
	s.nextID++
	s.users[user.ID] = &user
	return &user
}

func (s *UserService) Update(id int, user models.User) (*models.User, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	existingUser, exists := s.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}

	existingUser.Name = user.Name
	existingUser.Email = user.Email
	return existingUser, nil
}

func (s *UserService) Delete(id int) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.users[id]; !exists {
		return errors.New("user not found")
	}

	delete(s.users, id)
	return nil
}

