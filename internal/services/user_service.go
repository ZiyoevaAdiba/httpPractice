package services

import (
	"errors"
	"github.com/ZiyoevaAdiba/httpPractice/internal/models"
	"github.com/ZiyoevaAdiba/httpPractice/internal/storage"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/logger"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/myErrors"
	"go.uber.org/zap"
)

type UserService struct {
	storage *storage.UserStorage
	log     *logger.Logger
}

func New(storage *storage.UserStorage, log *logger.Logger) *UserService {
	return &UserService{
		storage: storage,
		log:     log,
	}
}

func (s *UserService) GetAll() ([]models.User, error) {
	s.storage.Mu.Lock()
	defer s.storage.Mu.Unlock()

	users, err := s.storage.ReadUsersFromFile()
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (s *UserService) GetByID(id int) (*models.User, error) {
	s.storage.Mu.Lock()
	defer s.storage.Mu.Unlock()

	users, err := s.storage.ReadUsersFromFile()
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		if user.ID == id {
			return &user, nil
		}
	}

	s.log.Error("User Not Found", zap.Int("user_id:", id))

	return nil, myErrors.ErrUserNotFound
}

func (s *UserService) Create(user models.User) error {
	s.storage.Mu.Lock()
	defer s.storage.Mu.Unlock()

	users, err := s.storage.ReadUsersFromFile()
	if err != nil {
		return err
	}

	for _, existingUser := range users {
		if existingUser.ID == user.ID {
			s.log.Error("User Already Exists", zap.Int("user_id:", user.ID))
			return myErrors.ErrUserAlreadyExists
		}
	}
	users = append(users, user)

	return s.storage.WriteToFile(users)
}

func (s *UserService) Update(id int, user models.User) error {
	s.storage.Mu.Lock()
	defer s.storage.Mu.Unlock()

	users, err := s.storage.ReadUsersFromFile()
	if err != nil {
		return err
	}

	for i, userRange := range users {
		if userRange.ID == id {
			users[i] = user
			return s.storage.WriteToFile(users)
		}
	}
	s.log.Error("User Not Found", zap.Int("user_id:", id))
	return errors.New("user not found")
}
