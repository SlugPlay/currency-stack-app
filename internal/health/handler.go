package health

import (
	"app/internal/config"
	"app/pkg/res"
	"log"

	"net/http"
)

type Handler struct {
	Conf *config.Config
}

type InfoResponseDTO struct {
	Version string `json:"version"`
	Service string `json:"service"`
	Author  string `json:"author"`
}

func NewHandler(conf *config.Config, router *http.ServeMux) {
	h := Handler{Conf: conf}
	router.HandleFunc("GET /info", h.GetInfo())
}

func (h *Handler) GetInfo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Get /info request")

		resp := InfoResponseDTO{
			Version: h.Conf.App.Version,
			Service: h.Conf.App.ServiceName,
			Author:  h.Conf.App.Author,
		}
		res.JSON(w, http.StatusOK, resp)

		log.Println("Processed /info request succesfully")
	}
}
