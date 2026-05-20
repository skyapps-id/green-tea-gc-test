package main

import (
	"log"
	"os"

	"github.com/ajii/green-tea-gc/internal/server"
)

func main() {
	port := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	gcMode := "Green Tea GC (Go 1.26)"
	if mode := os.Getenv("GC_MODE_LABEL"); mode != "" {
		gcMode = mode
	}

	log.Println("GOEXPERIMENT:", os.Getenv("GOEXPERIMENT"))

	s := server.New(server.Config{
		Port:   port,
		GCMode: gcMode,
		GOGC:   100,
	})

	s.Start()
}
