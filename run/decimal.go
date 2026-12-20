package run

import (
	"math/big"
	"strings"
)

// DivisionDecimals is the number of decimal places a division keeps (decision 113).
const DivisionDecimals = 10

// maxDigits ogranicza długość liczby: wynik dłuższy zatrzymuje uruchomienie błędem run.limit.
const maxDigits = 200

// Decimal is an exact decimal number: a whole coefficient and the number of decimal places. The zero value
// is 0. Trailing zeros after the point are not kept, so equal numbers have one form.
type Decimal struct {
	coef  *big.Int // nil means 0
	scale int
}

var ten = big.NewInt(10)

func pow10(n int) *big.Int { return new(big.Int).Exp(ten, big.NewInt(int64(n)), nil) }

// NewDecimal returns coef / 10^decimals.
func NewDecimal(coef int64, decimals int) Decimal {
	return Decimal{big.NewInt(coef), decimals}.norm()
}

// ParseDecimal reads digits with an optional sign and an optional point.
func ParseDecimal(s string) (Decimal, bool) {
	whole, frac, _ := strings.Cut(s, ".")
	digits := whole + frac
	if digits == "" || digits == "-" || digits == "+" || len(digits) > maxDigits {
		return Decimal{}, false
	}
	for i, r := range digits {
		if (r < '0' || r > '9') && !(i == 0 && (r == '-' || r == '+') && whole != "") {
			return Decimal{}, false
		}
	}
	c, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return Decimal{}, false
	}
	return Decimal{c, len(frac)}.norm(), true
}

func (d Decimal) c() *big.Int {
	if d.coef == nil {
		return new(big.Int)
	}
	return d.coef
}

// norm usuwa końcowe zera po przecinku.
func (d Decimal) norm() Decimal {
	c := new(big.Int).Set(d.c())
	s := d.scale
	q, r := new(big.Int), new(big.Int)
	for s > 0 {
		q.QuoRem(c, ten, r)
		if r.Sign() != 0 {
			break
		}
		c.Set(q)
		s--
	}
	if c.Sign() == 0 {
		s = 0
	}
	return Decimal{c, s}
}

// align sprowadza obie liczby do wspólnej liczby miejsc po przecinku.
func align(a, b Decimal) (*big.Int, *big.Int, int) {
	x, y := new(big.Int).Set(a.c()), new(big.Int).Set(b.c())
	switch {
	case a.scale < b.scale:
		x.Mul(x, pow10(b.scale-a.scale))
		return x, y, b.scale
	case a.scale > b.scale:
		y.Mul(y, pow10(a.scale-b.scale))
	}
	return x, y, a.scale
}

// Add returns d + e.
func (d Decimal) Add(e Decimal) Decimal {
	x, y, s := align(d, e)
	return Decimal{x.Add(x, y), s}.norm()
}

// Sub returns d - e.
func (d Decimal) Sub(e Decimal) Decimal { return d.Add(e.Neg()) }

// Neg returns -d.
func (d Decimal) Neg() Decimal { return Decimal{new(big.Int).Neg(d.c()), d.scale} }

// Mul returns d × e, exactly.
func (d Decimal) Mul(e Decimal) Decimal {
	return Decimal{new(big.Int).Mul(d.c(), e.c()), d.scale + e.scale}.norm()
}

// Cmp compares d and e: -1, 0 or 1.
func (d Decimal) Cmp(e Decimal) int {
	x, y, _ := align(d, e)
	return x.Cmp(y)
}

// Sign returns -1, 0 or 1.
func (d Decimal) Sign() int { return d.c().Sign() }

// Round returns d with at most decimals places after the point; a half goes away from zero. A negative
// number of places rounds to tens, hundreds and so on.
func (d Decimal) Round(decimals int) Decimal {
	if decimals >= d.scale {
		return d.norm()
	}
	return roundQuo(d.c(), pow10(d.scale-decimals), decimals)
}

// Quo returns d / e with DivisionDecimals places, a half away from zero. The caller checks that e is not 0.
func (d Decimal) Quo(e Decimal) Decimal {
	x, y, _ := align(d, e)
	x.Mul(x, pow10(DivisionDecimals))
	return roundQuo(x, y, DivisionDecimals)
}

// roundQuo: x / y zaokrąglone do liczby całkowitej (połówka od zera), jako liczba o scale miejscach.
func roundQuo(x, y *big.Int, scale int) Decimal {
	neg := (x.Sign() < 0) != (y.Sign() < 0)
	ax, ay := new(big.Int).Abs(x), new(big.Int).Abs(y)
	q, r := new(big.Int).QuoRem(ax, ay, new(big.Int))
	if r.Lsh(r, 1).Cmp(ay) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if neg {
		q.Neg(q)
	}
	if scale < 0 {
		q.Mul(q, pow10(-scale))
		scale = 0
	}
	return Decimal{q, scale}.norm()
}

// Int64 returns d as a whole number; ok is false when d has a fraction or does not fit.
func (d Decimal) Int64() (int64, bool) {
	n := d.norm()
	if n.scale != 0 || !n.coef.IsInt64() {
		return 0, false
	}
	return n.coef.Int64(), true
}

// digits: liczba cyfr współczynnika, do limitu pamięci.
func (d Decimal) digits() int { return len(d.c().Text(10)) + d.scale }

// String writes the number with a point and without an exponent: "12.5", "-0.07", "3".
func (d Decimal) String() string {
	n := d.norm()
	text := new(big.Int).Abs(n.coef).Text(10)
	if n.scale > 0 {
		for len(text) <= n.scale {
			text = "0" + text
		}
		text = text[:len(text)-n.scale] + "." + text[len(text)-n.scale:]
	}
	if n.coef.Sign() < 0 {
		text = "-" + text
	}
	return text
}
