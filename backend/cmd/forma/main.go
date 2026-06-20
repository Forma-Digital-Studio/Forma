package main

import (
	"context"
	"forma/internal/core/config"
	corePostgres "forma/internal/core/repository/postgres"
	"forma/internal/core/transport/http/middleware"
	"forma/internal/core/transport/http/server"
	requestPostgres "forma/internal/features/request/repository/postgres"
	"forma/internal/features/request/service"
	"forma/internal/features/request/transport"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

func main() {
	cfg := config.NewConfigMust()
	time.Local = time.UTC

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	postgresCli, err := corePostgres.New(ctx, corePostgres.NewConfigMust())
	if err != nil {
		log.Println("failed to init postgres DB:", err.Error())
		os.Exit(1)
	}
	defer postgresCli.Close()

	validate := validator.New()
	router := chi.NewRouter()

	router.Use(middleware.Auth(cfg.SecretToken))

	requestPostgresRepository := requestPostgres.NewRepo(postgresCli)
	requestService := service.New(requestPostgresRepository)
	requestTransport := transport.New(requestService, validate)

	router.Route("/api", func(r chi.Router) {
		r.Post("/save/request", requestTransport.SaveRequest)
		r.Get("/get/requests", requestTransport.GetRequests)
	})

	httpServer := server.NewHTTPServer(router)
	if err = httpServer.Run(ctx); err != nil {
		log.Println("HTTP server run error: ", err.Error())
	}
}
