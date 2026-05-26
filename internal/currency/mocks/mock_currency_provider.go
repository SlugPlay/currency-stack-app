package mocks

import "app/internal/currency"

type MockCurrencyProvider struct {
	FetchRatesFunc  func(date string) ([]currency.Currency, error)
	FetchRatesCalls []string
}

func (m *MockCurrencyProvider) FetchRates(date string) ([]currency.Currency, error) {
	m.FetchRatesCalls = append(m.FetchRatesCalls, date)
	if m.FetchRatesFunc == nil {
		return nil, nil
	}
	return m.FetchRatesFunc(date)
}
