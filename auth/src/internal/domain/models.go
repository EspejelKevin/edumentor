package domain

import "gorm.io/gorm"

type Rol struct {
	ID    int    `gorm:"primaryKey;autoIncrement"`
	Name  string `gorm:"unique"`
	Users []User
}

type User struct {
	gorm.Model
	Name       string
	LastName   string
	Email      string `gorm:"unique"`
	UserName   string `gorm:"unique"`
	Enrollment string `gorm:"unique"`
	Password   string `gorm:"size:256"`
	Phone      string
	Age        int
	Active     bool   `gorm:"default:true"`
	Verified   bool   `gorm:"default:false"`
	Photo      []byte `gorm:"type:longblob"`
	RolID      int
}
