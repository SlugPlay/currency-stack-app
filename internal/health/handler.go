package health

import (
	"app/internal/config"
	"app/pkg/res"
	"context"
	"log"

	"net/http"
)

type Handler struct {
	Conf    *config.Config
	Service HealthService
}

//go:generate mockery --name HealthService --filename mock_health_service.go --outpkg mocks --output ./mocks --structname MockHealthService

type HealthService interface {
	Readiness(ctx context.Context) ReadinessResult
}

type InfoResponseDTO struct {
	Version     string `json:"version"`
	Service     string `json:"service"`
	Author      string `json:"author"`
	Environment string `json:"environment"`
}

type LivenessResponseDTO struct {
	Status string `json:"status"`
}

func NewHandler(conf *config.Config, service HealthService, router *http.ServeMux) {
	h := Handler{Conf: conf, Service: service}
	router.HandleFunc("GET /info", h.GetInfo())
	router.HandleFunc("GET /health/readiness", h.GetReadiness())
	router.HandleFunc("GET /health/liveness", h.GetLiveness())
}

func (h *Handler) GetInfo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Get /info request")

		resp := InfoResponseDTO{
			Version:     h.Conf.Version,
			Service:     h.Conf.ServiceName,
			Author:      h.Conf.Author,
			Environment: h.Conf.Environment,
		}
		res.JSON(w, http.StatusOK, resp)

		log.Println("Processed /info request succesfully")
	}
}

func (h *Handler) GetReadiness() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Get /health/readiness request")

		result := h.Service.Readiness(r.Context())

		status := http.StatusOK
		if result.Status != "up" {
			status = http.StatusServiceUnavailable
		}
		res.JSON(w, status, result)

		log.Println("Processed /health/readiness request succesfully")
	}
}

func (h *Handler) GetLiveness() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Get /health/liveness request")

		res.JSON(w, http.StatusOK, LivenessResponseDTO{Status: "up"})

		log.Println("Processed /health/liveness request succesfully")
	}
}
