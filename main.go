package main

import (
	"app/internal/client"
	"app/internal/config"
	"app/internal/currency"
	"app/internal/health"

	"log"
	"net/http"
	"time"
)

func main() {
	conf := config.NewConfig()
	mainRouter := http.NewServeMux()

	cbrfClient := client.NewCBRFClient(conf.URL)

	healthService := health.NewService(cbrfClient)
	health.NewHandler(conf, healthService, mainRouter)

	currencyService := currency.NewService(cbrfClient)
	currency.NewHandler(conf, currencyService, mainRouter)

	httpServer := &http.Server{
		Addr:              conf.Port,
		Handler:           mainRouter,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Application started on port %s", conf.Port)

	_ = httpServer.ListenAndServe()

}
