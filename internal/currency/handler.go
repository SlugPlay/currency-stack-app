package currency

import (
	"app/internal/config"
	"app/pkg/res"
	"log"

	"net/http"
	"strings"
)

type Handler struct {
	Conf    *config.Config
	Service CurrencyService
}

type CurrencyService interface {
	GetCurrencyRates(date string) ([]Currency, error)
}

type CurrencyResponseDTO struct {
	Service string             `json:"service"`
	Data    map[string]float64 `json:"data"`
}

func NewHandler(conf *config.Config, service CurrencyService, router *http.ServeMux) {
	h := Handler{
		Conf:    conf,
		Service: service,
	}
	router.HandleFunc("GET /info/currency", h.GetCurrency())
}

func (h *Handler) GetCurrency() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("Get /info/currency request")

		currencyParam := r.URL.Query().Get("currency")
		dateParam := r.URL.Query().Get("date")

		rates, _ := h.Service.GetCurrencyRates(dateParam)

		ratesProcessed := make(map[string]float64)

		if currencyParam == "" {
			for _, rate := range rates {
				ratesProcessed[rate.CharCode] = rate.Value
			}
		} else {
			for _, rate := range rates {
				if strings.ToUpper(currencyParam) == rate.CharCode {
					ratesProcessed[rate.CharCode] = rate.Value
				}
			}
		}

		resp := CurrencyResponseDTO{
			Service: h.Conf.App.ServiceName,
			Data:    ratesProcessed,
		}

		res.JSON(w, http.StatusOK, resp)
		log.Println("Processed /info/currency request succesfully")
	}
}
