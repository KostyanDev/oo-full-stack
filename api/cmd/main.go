package main

import (
	"log"
	"oo-api/internal/app"
	"os"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
	os.Exit(0)
}
