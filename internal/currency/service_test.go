package currency_test

import (
	"app/internal/currency"
	"app/internal/currency/mocks"
	"testing"
)

func TestService_GetCurrencyRates_UsesProvidedDate(t *testing.T) {
	mock := &mocks.MockCurrencyProvider{
		FetchRatesFunc: func(date string) ([]currency.Currency, error) {
			return []currency.Currency{{CharCode: "USD", Value: 90.5}}, nil
		},
	}
	service := currency.NewService(mock)

	rates, err := service.GetCurrencyRates("2026-05-17")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.FetchRatesCalls) != 1 {
		t.Fatalf("expected 1 call to provider, got %d", len(mock.FetchRatesCalls))
	}
	if mock.FetchRatesCalls[0] != "17/05/2026" {
		t.Errorf("expected date '17/05/2026', got %q", mock.FetchRatesCalls[0])
	}

	if len(rates) != 1 || rates[0].CharCode != "USD" || rates[0].Value != 90.5 {
		t.Errorf("unexpected rates result: %+v", rates)
	}
}

func TestService_GetCurrencyRates_EmptyDateUsesToday(t *testing.T) {
	mock := &mocks.MockCurrencyProvider{
		FetchRatesFunc: func(date string) ([]currency.Currency, error) {
			return nil, nil
		},
	}
	service := currency.NewService(mock)

	_, err := service.GetCurrencyRates("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.FetchRatesCalls) != 1 {
		t.Fatalf("expected 1 call to provider, got %d", len(mock.FetchRatesCalls))
	}
	if mock.FetchRatesCalls[0] == "" {
		t.Error("expected provider to be called with a non-empty date")
	}
}
