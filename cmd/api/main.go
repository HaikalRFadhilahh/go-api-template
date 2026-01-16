package main

import (
	"fmt"
	"os"

	"github.com/haikalrfadhilahh/go-api-template/internal/server"
	"github.com/joho/godotenv"
)

func main() {
	// READ ENV FROM FILES
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error Read .env Files From Project!")
	}

	// CREATE OBJ API SERVER
	s := server.APIServer{
		Address: os.Getenv("APP_HOST"),
		Port:    os.Getenv("APP_PORT"),
		AppUrl:  os.Getenv("APP_URL"),
	}

	// RUNNING SERVER
	s.Init()
}
