package run

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/polestorm/goslogicgo/syntax"
)

// builtin computes a built-in function. An empty argument gives an empty result, except for coalesce and nullif.
func (x *exec) builtin(e *syntax.CallExpr, args []any) any {
	name := strings.ToLower(e.Name.Text)
	arg := func(i int) any {
		if i < len(args) {
			return args[i]
		}
		return nil
	}
	switch name {
	case "coalesce":
		for _, a := range args {
			if a != nil {
				return a
			}
		}
		return nil
	case "nullif":
		if same(arg(0), arg(1)) {
			return nil
		}
		return arg(0)
	case "today":
		if x.in.m.opts.Today == nil {
			x.fail(ErrHost, "the machine was given no date for today()")
		}
		y, m, d := x.in.m.opts.Today().Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	case "passwordverify":
		// the answer is always yes or no: an empty password and an empty hash match nothing
		password, _ := arg(0).(string)
		stored, _ := arg(1).(string)
		if password == "" || stored == "" {
			return false
		}
		x.spend(passwordSteps)
		return verifyPassword(password, stored)
	case "list":
		return x.list(args)
	case "repeated":
		return x.repeated(e, arg(0), arg(1))
	case "split":
		return x.split(arg(0), arg(1))
	case "join":
		return x.join(arg(0), arg(1))
	case "position":
		// an empty text holds nothing and nothing is found by an empty one (point 183)
		t, _ := arg(0).(string)
		searched, _ := arg(1).(string)
		i := strings.Index(t, searched)
		if searched == "" || i < 0 {
			return int64(0)
		}
		return int64(utf8.RuneCountInString(t[:i]) + 1)
	}
	for _, a := range args {
		if a == nil {
			return nil
		}
	}
	whole := func(i int) int64 {
		n, ok := wholeOf(arg(i))
		if !ok {
			x.fail(ErrOverflow, "%s takes a whole number here", e.Name.Text)
		}
		return n
	}
	day := func(i int) time.Time {
		t, _ := arg(i).(time.Time)
		return t
	}
	str := func(i int) string {
		s, _ := arg(i).(string)
		return s
	}
	switch name {
	case "upper":
		return strings.ToUpper(str(0))
	case "lower":
		return strings.ToLower(str(0))
	case "trim":
		return strings.TrimSpace(str(0))
	case "passwordhash":
		// an empty password has no hash: an empty value gives an empty one
		if str(0) == "" {
			return nil
		}
		if x.in.m.opts.Random == nil {
			x.fail(ErrHost, "the machine was given no source of random bytes for passwordHash")
		}
		x.spend(passwordSteps)
		salt := make([]byte, passwordSaltBytes)
		if _, err := x.in.m.opts.Random(salt); err != nil {
			x.fail(ErrHost, "random bytes for passwordHash: %v", err)
		}
		out, err := hashPassword(str(0), salt, passwordIterations)
		if err != nil {
			x.fail(ErrInternal, "passwordHash: %v", err)
		}
		return out
	case "md5":
		// the MD5 hash of a text in UTF-8, 32 lower-case hexadecimal digits (RFC 1321); only for reading old databases
		sum := md5.Sum([]byte(str(0)))
		return hex.EncodeToString(sum[:])
	case "sha256":
		// the SHA-256 hash of a text in UTF-8, 64 lower-case hexadecimal digits (FIPS 180-4)
		sum := sha256.Sum256([]byte(str(0)))
		return hex.EncodeToString(sum[:])
	case "substring":
		count := int64(math.MaxInt64)
		if len(args) > 2 {
			count = whole(2)
		}
		return substring(str(0), whole(1), count)
	case "length":
		return int64(utf8.RuneCountInString(str(0)))
	case "replace":
		if str(1) == "" {
			return str(0)
		}
		if n := strings.Count(str(0), str(1)); len(str(0))+n*len(str(2)) > maxText {
			x.fail(ErrLimit, "a text longer than %d bytes", maxText)
		}
		return strings.ReplaceAll(str(0), str(1), str(2))
	case "abs":
		switch v := arg(0).(type) {
		case int64:
			if v == math.MinInt64 {
				x.fail(ErrOverflow, "the number does not fit a whole number")
			}
			if v < 0 {
				return -v
			}
			return v
		case Decimal:
			if v.Sign() < 0 {
				return v.Neg()
			}
			return v
		}
	case "round":
		if len(args) > 1 {
			places := whole(1)
			if places < -maxDigits || places > maxDigits {
				x.fail(ErrLimit, "round to %d places", places)
			}
			return round(toDecimal(arg(0)), int(places))
		}
		n, ok := round(toDecimal(arg(0)), 0).Int64()
		if !ok {
			x.fail(ErrOverflow, "the result of round does not fit a whole number")
		}
		return n
	case "div", "mod":
		a, b := whole(0), whole(1)
		if b == 0 {
			x.fail(ErrDivideByZero, "division by zero")
		}
		if a == math.MinInt64 && b == -1 {
			if name == "mod" {
				return int64(0)
			}
			x.fail(ErrOverflow, "the result of div does not fit a whole number")
		}
		if name == "div" {
			return a / b // towards zero, as in database engines
		}
		return a % b
	case "date":
		// a date from a year, a month and a day; a day that is not in the calendar is an error, not a shift
		y, mo, d := whole(0), whole(1), whole(2)
		if y < 1 || y > 9999 || mo < 1 || mo > 12 || d < 1 || d > 31 {
			x.fail(ErrOverflow, "there is no date %d-%d-%d", y, mo, d)
		}
		out := time.Date(int(y), time.Month(mo), int(d), 0, 0, 0, 0, time.UTC)
		if out.Day() != int(d) {
			x.fail(ErrOverflow, "there is no date %d-%d-%d", y, mo, d)
		}
		return out
	case "weekday":
		// ISO 8601: 1 is Monday, 7 is Sunday
		return int64((int(day(0).Weekday())+6)%7 + 1)
	case "year":
		return int64(day(0).Year())
	case "month":
		return int64(day(0).Month())
	case "day":
		return int64(day(0).Day())
	case "adddays", "addmonths", "addyears":
		n := whole(1)
		if n < -4_000_000 || n > 4_000_000 {
			x.fail(ErrOverflow, "%s by %d", e.Name.Text, n)
		}
		t := day(0)
		var out time.Time
		switch name {
		case "adddays":
			out = t.AddDate(0, 0, int(n))
		case "addmonths":
			out = addMonths(t, int(n))
		default:
			out = addMonths(t, int(n)*12)
		}
		if out.Year() < 1 || out.Year() > 9999 {
			x.fail(ErrOverflow, "the date leaves the years 1 to 9999")
		}
		return out
	case "daysbetween":
		a, b := day(0), day(1)
		from := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
		to := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
		return int64(to.Sub(from).Hours() / 24)
	}
	x.fail(ErrNotSupported, "this machine does not have the function %s yet", e.Name.Text)
	return nil
}

// addMonths moves a date by months; when the target month is shorter, it gives its last day (point 120).
func addMonths(t time.Time, months int) time.Time {
	y, m, d := t.Date()
	h, min, s := t.Clock()
	first := time.Date(y, m, 1, h, min, s, 0, t.Location()).AddDate(0, months, 0)
	last := first.AddDate(0, 1, -1).Day()
	if d > last {
		d = last
	}
	return time.Date(first.Year(), first.Month(), d, h, min, s, 0, t.Location())
}

// substring gives count characters from the place start, counted from 1. What lies outside the text is left out, so the
// places before the first character count too: substring("abc", 0, 2) is "a" (point 182).
func substring(t string, start, count int64) string {
	if start < 1 {
		if count != math.MaxInt64 {
			if start < -(1 << 62) {
				return ""
			}
			count += start - 1
		}
		start = 1
	}
	if count <= 0 {
		return ""
	}
	from, place := len(t), int64(0)
	for i := range t {
		if place++; place == start {
			from = i
		} else if place > start && place-start == count {
			return t[from:i]
		}
	}
	return t[from:]
}
