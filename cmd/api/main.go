package main

import (
	"github.com/joho/godotenv"
	"goakm/cmd/server"
	"log"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error", err)
	}
	server.Run()

}
