package ports

import "github.com/FelipeTriana/MarketGo/internal/domain"

type UserService interface {
	CreateUser(user domain.User) (id interface{}, err error)
}

type UserRepository interface {
	InsertUser(user domain.User) (id interface{}, err error)
}
