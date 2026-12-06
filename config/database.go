package config

import (
	"log"
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	path:= os.Getenv("DB_PATH")
	if path == "" {
 path = "school.db"
}

	db, err:= gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err!= nil {
 log.Fatal("Database connect হয়নি: ", err)
}

	DB = db
	log.Println("Database connect হয়েছে")
}