package storage

import (
	"encoding/json"
	"github.com/ZiyoevaAdiba/httpPractice/internal/models"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/logger"
	"go.uber.org/zap"
	"os"
	"sync"
)

type UserStorage struct {
	Mu       sync.Mutex
	FileName string
	log      *logger.Logger
}

func New(filename string, log *logger.Logger) *UserStorage {
	return &UserStorage{
		FileName: filename,
		log:      log,
	}
}

func (u *UserStorage) ReadUsersFromFile() ([]models.User, error) {
	data, err := os.ReadFile(u.FileName)
	if err != nil {
		u.log.Error("Error reading from file", zap.String("fileName:", u.FileName))
		return nil, err
	}

	var users []models.User
	if err := json.Unmarshal(data, &users); err != nil {
		u.log.Error("Error while unmarshalling data from file",
			zap.String("fileName:", u.FileName))

		return nil, err
	}

	return users, nil
}

func (u *UserStorage) WriteToFile(users []models.User) error {
	data, err := json.MarshalIndent(users, "", "	")
	if err != nil {
		u.log.Error("Error while converting data to json")
		return err
	}

	if err := os.WriteFile(u.FileName, data, 0644); err != nil {
		u.log.Error("Error while writing to file", zap.String("fileName:", u.FileName))
		return err
	}
	return nil
}
