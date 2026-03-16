package currency

type Currency struct {
	ValuteID  string
	NumCode   int64
	CharCode  string
	Nominal   int64
	Name      string
	Value     float64
	VunitRate float64
}
