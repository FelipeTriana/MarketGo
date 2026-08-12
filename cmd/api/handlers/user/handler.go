package user

import "github.com/FelipeTriana/MarketGo/internal/ports"

type Handler struct {
	UserService ports.UserService
}
