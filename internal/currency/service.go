package currency

import (
	"time"
)

type Service struct {
	Provider CurrencyProvider
}

func NewService(provider CurrencyProvider) *Service {
	return &Service{
		Provider: provider,
	}
}

//go:generate mockery --name CurrencyProvider --filename mock_currency_provider.go --outpkg mocks --output ./mocks --structname MockCurrencyProvider

type CurrencyProvider interface {
	FetchRates(date string) ([]Currency, error)
}

func (s *Service) GetCurrencyRates(date string) ([]Currency, error) {

	if date == "" {
		date = time.Now().Format("02/01/2006")
	} else {
		parsedDate, _ := time.Parse("2006-01-02", date)
		date = parsedDate.Format("02/01/2006")
	}

	result, _ := s.Provider.FetchRates(date)

	return result, nil
}
