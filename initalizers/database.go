package initalizers

import (
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectToDB() {

	var err error
	var dsn string = os.Getenv("DB")
	if dsn == "" {
		log.Fatal("DB URL not provided")
	}
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatalf("Failed to connecto to databse %v", err.Error())
		return
	}

}
