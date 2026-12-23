package main

import (
	"portfolio_server/initalizers"
	"portfolio_server/models"
)

func init() {
	initalizers.LoadEnvVariables()
	initalizers.ConnectToDB()
}

func main() {
	initalizers.DB.AutoMigrate(&models.Contact{})
}
