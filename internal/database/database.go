package database

import (
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(name string) {

	var err error

	DB, err = gorm.Open(sqlite.Open(name), &gorm.Config{})

	if err != nil {
		log.Fatal(err)
	} else {

	}
}
