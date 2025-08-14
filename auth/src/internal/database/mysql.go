package database

import (
	"log"

	"github.com/EspejelKevin/edumentor/src/internal/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Database interface {
	GetDB() *gorm.DB
}

type MySQL struct {
	db *gorm.DB
}

func NewMySQL(dsn string) *MySQL {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalln("error while connecting with MySQL:", err)
	}

	err = db.AutoMigrate(&domain.Rol{}, &domain.User{})
	if err != nil {
		log.Fatalln("error during migration models:", err)
	}

	return &MySQL{db}
}

func (mysql *MySQL) GetDB() *gorm.DB {
	return mysql.db
}
