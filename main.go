package main

import (
	"fmt"
	"time-tracker/database"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	db, err := database.InitConnection()
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(db)
}
