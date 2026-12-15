package main

import (
	"log"
	"os"

	"go-learning/database"
	"go-learning/handler"
	"go-learning/repository"
	"go-learning/router"
	"go-learning/service"
)

func main() {
	if err := run(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}

func run() error {
	db, err := database.Connect()
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		return err
	}

	repo := repository.NewUserRepository(db)
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	r := router.Setup(h)

	return r.Run("127.0.0.1:8080")
}
