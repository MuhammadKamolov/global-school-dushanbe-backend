package main

import (
	"global/internal/app"
	"log"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatalf("app failed: %v", err)
	}
}
