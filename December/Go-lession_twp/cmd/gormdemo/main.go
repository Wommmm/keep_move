package main

import (
	"fmt"

	"go-learning/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID   int
	Name string
	Age  int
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

	// 查询需要删除的用户
	var u User

	result := db.Debug().
		Where("name = ?", "Kevin-GORM").
		Order("id DESC").
		First(&u)

	if result.Error != nil {
		fmt.Println(result.Error)
		return
	}

	fmt.Println("准备删除:", u)

	// 删除用户
	result = db.Debug().Delete(&u)

	if result.Error != nil {
		fmt.Println(result.Error)
		return
	}

	fmt.Println("删除记录数:", result.RowsAffected)
}
