package user

import (
	"context"
	"fmt"
	"log"

	"github.com/FelipeTriana/MarketGo/internal/domain"
)

func (r Repository) InsertUser(user domain.User) (id interface{}, err error) {

	collection := r.Client.Database("go-db").Collection("users")
	insertResult, err := collection.InsertOne(context.Background(), user)
	if err != nil {
		log.Println(err.Error())
		return nil, fmt.Errorf("error inserting user: %w", err)
	}

	return insertResult.InsertedID, nil

}
