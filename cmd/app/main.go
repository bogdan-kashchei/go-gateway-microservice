package main

import (
	stdhttp "net/http"
	"log"
	"os"
	"os/signal"
	"time"
	"context"

	"go-gateway/internal/config"
	"go-gateway/internal/http"
	"go-gateway/internal/rabbit"
)

func main() {
	cfg := config.Load()

	r, err := rabbit.NewRabbit(cfg.RabbitDSN)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer r.Close()

	handler := http.NewHandler(r)

	apiServer := &stdhttp.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: http.InitRouter(handler),
	}

	go func() {
		log.Println("API listening on :" + cfg.AppPort)
		if err := apiServer.ListenAndServe(); err != nil && err != stdhttp.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	log.Println("Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = apiServer.Shutdown(ctx)

	log.Println("Stopped gracefully")
}
