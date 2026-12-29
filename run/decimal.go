package run

import (
	"strings"

	"github.com/polestorm/godecimalgo/decimal"
	"github.com/polestorm/goslogicgo/check"
)

// DivisionDecimals is the number of decimal places a division keeps (decision 113).
const DivisionDecimals = 10

// maxDigits ogranicza długość liczby: wynik dłuższy zatrzymuje uruchomienie błędem run.limit.
const maxDigits = check.MaxNumberDigits

// Decimal is an exact decimal number. The machine keeps its numbers without trailing zeros after the point, so
// that a number put into a text looks the same however it was computed.
type Decimal = decimal.Decimal

// NewDecimal returns coef / 10^decimals.
func NewDecimal(coef int64, decimals int) Decimal { return decimal.New(coef, decimals).Normalize() }

// ParseDecimal reads digits with an optional sign and an optional point. The result is false for any other text
// and for one longer than the machine holds.
func ParseDecimal(s string) (Decimal, bool) {
	if len(strings.Replace(s, ".", "", 1)) > maxDigits {
		return Decimal{}, false
	}
	d, err := decimal.Parse(s)
	return d.Normalize(), err == nil
}

// divide dzieli z dokładnością z pkt 113, połówka od zera; wywołujący sprawdza, że b nie jest zerem.
func divide(a, b Decimal) Decimal {
	return a.Quo(b, DivisionDecimals, decimal.HalfAway).Normalize()
}

// round zaokrągla, połówka od zera; ujemna liczba miejsc zaokrągla do dziesiątek, setek i tak dalej.
func round(d Decimal, places int) Decimal { return d.Round(places, decimal.HalfAway).Normalize() }
