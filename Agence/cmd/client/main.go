package main

import (
	"os"

	"example.com/Gironde_API_G5/client/api"
	"example.com/Gironde_API_G5/client/menu"
)

func main() {

	baseURL := os.Getenv("API_URL")

	if baseURL == "" {
		baseURL = "http://127.0.0.1:8080"
	}

	client := api.NewClient(baseURL)

	menu.Start(client)
}
