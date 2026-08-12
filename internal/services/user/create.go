package user

import (
	"fmt"
	"log"
	"time"

	"github.com/FelipeTriana/MarketGo/internal/domain"
)

func (s Service) CreateUser(user domain.User) (id interface{}, err error) {

	user.CreationTime = time.Now().UTC()

	insertedID, err := s.Repo.InsertUser(user)

	if err != nil {
		log.Println(err.Error())
		return nil, fmt.Errorf("error inserting user: %w", err)
	}

	return insertedID, nil
}
