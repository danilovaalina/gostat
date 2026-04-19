package main

import (
	"log"
	"os"
	"runtime/debug"
	"strconv"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "8080"
	}

	gcPercent := os.Getenv("GC_PERCENT")
	if gcPercent != "" {
		value, err := strconv.Atoi(gcPercent)
		if err == nil {
			debug.SetGCPercent(value)
			log.Printf("GC Percent set to: %d", value)
		}
	}

	// Создаем наш сервер-экспортер
	server := NewMetricsServer()

	// Запускаем
	log.Printf("Metrics server is running on %s", addr)
	if err := server.Start(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
