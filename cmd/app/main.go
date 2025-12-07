package main

import (
	"log"
	"go-gateway/internal/config"
	"go-gateway/internal/http"
	"go-gateway/internal/rabbit"
)

func main() {
	cfg := config.Load()

    r, err := rabbit.NewRabbit(cfg.RabbitDSN)
    if err != nil {
		log.Fatal("RabbitMQ connection error:", err)
    }
	defer r.Close()

	handler := http.NewHandler(r)

	http.InitServer(handler)
}
