package database

import (
	"fmt"

	"go-learning/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect() (*gorm.DB, error) {
	dsn, err := config.DatabaseDSN()
	if err != nil {
		return nil, fmt.Errorf("读取数据库配置失败：%w", err)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("数据库连接失败：%w", err)
	}
	return db, nil
}
