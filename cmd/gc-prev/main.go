package main

import (
	"os"

	"github.com/ajii/green-tea-gc/internal/server"
)

func main() {
	port := ":8081"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	gcMode := "Default GC (Go 1.25)"
	if mode := os.Getenv("GC_MODE_LABEL"); mode != "" {
		gcMode = mode
	}

	s := server.New(server.Config{
		Port:   port,
		GCMode: gcMode,
		GOGC:   100,
	})

	s.Start()
}
