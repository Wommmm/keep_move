package main

import (
	"fmt"

	"go-learning/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID      int
	Name    string
	Age     int
	Servers []Server `gorm:"foreignKey:UserID"`
}

type Server struct {
	ID     int
	Name   string
	UserID int
}

func main() {
	dsn, err := config.DatabaseDSN()
	if err != nil {
		fmt.Println(err)
		return
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println(err)
		return
	}

	sqlDB, err := db.DB()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer sqlDB.Close()

	var users []User

	result := db.Debug().
		Preload("Servers").
		Find(&users)

	if result.Error != nil {
		fmt.Println(result.Error)
		return
	}

	for _, u := range users {
		fmt.Println("用户:", u.Name)

		for _, s := range u.Servers {
			fmt.Println("  服务器:", s.Name)
		}
	}
}
