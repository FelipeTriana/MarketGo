package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/FelipeTriana/MarketGo/cmd/api/handlers/user"
	"github.com/FelipeTriana/MarketGo/internal/repositories/mongo"
	userMongo "github.com/FelipeTriana/MarketGo/internal/repositories/mongo/user"
	userService "github.com/FelipeTriana/MarketGo/internal/services/user"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using environment variables from system")
	}

	ginEngine := gin.Default()

	client, err := mongo.ConnectClient(os.Getenv("MONGO_URI"))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	userRepo := userMongo.Repository{
		Client: client,
	}

	userSrv := userService.Service{
		Repo: userRepo,
	}

	userHandler := user.Handler{
		UserService: userSrv,
	}

	ginEngine.POST("/users", userHandler.CreateUser)

	log.Fatalln(ginEngine.Run(":8001"))

}
