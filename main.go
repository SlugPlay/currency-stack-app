package main

import (
	"app/internal/client"
	"app/internal/config"
	"app/internal/currency"
	"app/internal/health"

	"log"
	"net/http"
)

func main() {
	conf := config.NewConfig()
	mainRouter := http.NewServeMux()

	health.NewHandler(conf, mainRouter)

	cbrfClient := client.NewCBRFClient(conf.Currency.URL)
	currencyService := currency.NewService(cbrfClient)
	currency.NewHandler(conf, currencyService, mainRouter)

	httpServer := &http.Server{
		Addr:    conf.App.Port,
		Handler: mainRouter,
	}

	log.Printf("Application started on port %s", conf.App.Port)

	httpServer.ListenAndServe()

}
