package client

import (
	"app/internal/currency"

	"context"
	"encoding/xml"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

type CBRFResponseDTO struct {
	XMLName xml.Name    `xml:"ValCurs"`
	Date    string      `xml:"Date,attr"`
	Name    string      `xml:"name,attr"`
	Valutes []ValuteDTO `xml:"Valute"`
}

type ValuteDTO struct {
	ValuteID  string `xml:"ID,attr"`
	NumCode   string `xml:"NumCode"`
	CharCode  string `xml:"CharCode"`
	Nominal   string `xml:"Nominal"`
	Name      string `xml:"Name"`
	Value     string `xml:"Value"`
	VunitRate string `xml:"VunitRate"`
}

type CBRFClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewCBRFClient(url string) *CBRFClient {
	return &CBRFClient{
		baseURL: url,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *CBRFClient) Check(ctx context.Context) (string, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL, nil)
	if err != nil {
		return c.baseURL, false
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return c.baseURL, false
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	return c.baseURL, resp.StatusCode >= 200 && resp.StatusCode < 400
}

func (c *CBRFClient) FetchRates(date string) ([]currency.Currency, error) {
	requestURL := c.baseURL + "?date_req=" + date

	req, _ := http.NewRequest(http.MethodGet, requestURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, _ := c.httpClient.Do(req)
	defer func() {
		_ = resp.Body.Close()
	}()

	var CBRFResponseDTO CBRFResponseDTO
	decoder := xml.NewDecoder(resp.Body)
	decoder.CharsetReader = charset.NewReaderLabel

	_ = decoder.Decode(&CBRFResponseDTO)

	return mapper(CBRFResponseDTO), nil
}

func mapper(dto CBRFResponseDTO) []currency.Currency {
	result := make([]currency.Currency, 0, len(dto.Valutes))

	for _, v := range dto.Valutes {
		value, _ := strconv.ParseFloat(strings.ReplaceAll(v.Value, ",", "."), 64)
		vunitRate, _ := strconv.ParseFloat(strings.ReplaceAll(v.VunitRate, ",", "."), 64)
		numCode, _ := strconv.ParseInt(v.NumCode, 10, 64)
		nominal, _ := strconv.ParseInt(v.Nominal, 10, 64)

		model := currency.Currency{
			ValuteID:  v.ValuteID,
			NumCode:   numCode,
			CharCode:  v.CharCode,
			Nominal:   nominal,
			Name:      v.Name,
			Value:     value,
			VunitRate: vunitRate,
		}

		result = append(result, model)

	}

	return result
}
