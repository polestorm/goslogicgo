package sqltext

import "github.com/polestorm/goslogicgo/syntax"

// call writes a built-in function so that on every engine it gives the result from the specification (points 90, 91, 95).
// The notation for MySQL and PostgreSQL comes from the documentation of the engines and has not been run on a live
// database yet; the notation for SQLite is checked by docs/testing.md.
func (r *renderer) call(n *syntax.SQLCall) {
	switch n.Func {
	case "upper", "lower", "trim", "replace", "substring", "length":
		r.text(n.Args...)
	}
	arg := func(i int) {
		if i < len(n.Args) {
			r.node(n.Args[i])
		} else {
			r.fail("%s with %d arguments", n.Func, len(n.Args))
		}
	}
	// seq writes a template: constant text interleaved with the arguments of the given numbers
	seq := func(parts ...any) {
		for _, p := range parts {
			switch p := p.(type) {
			case string:
				r.w(p)
			case int:
				arg(p)
			}
		}
	}
	// plain: the same name on every engine, arguments separated by commas
	plain := func(name string) {
		r.w(name, "(")
		for i := range n.Args {
			r.sep(i)
			arg(i)
		}
		r.w(")")
	}
	d := r.d
	switch n.Func {
	case "coalesce", "nullif", "upper", "lower", "trim", "abs", "replace", "sum", "min", "max", "avg":
		plain(map[string]string{"coalesce": "COALESCE", "nullif": "NULLIF", "upper": "UPPER", "lower": "LOWER",
			"trim": "TRIM", "abs": "ABS", "replace": "REPLACE", "sum": "SUM", "min": "MIN", "max": "MAX", "avg": "AVG"}[n.Func])
	case "count":
		switch {
		case n.Star:
			r.w("COUNT(*)")
		case n.Distinct:
			seq("COUNT(DISTINCT ", 0, ")")
		default:
			seq("COUNT(", 0, ")")
		}
	case "length":
		if d == SQLite {
			plain("LENGTH")
		} else {
			plain("CHAR_LENGTH")
		}
	case "substring":
		if d == SQLite {
			plain("SUBSTR")
		} else {
			plain("SUBSTRING")
		}
	case "round":
		switch {
		case len(n.Args) > 1 && d == PostgreSQL:
			seq("ROUND(CAST(", 0, " AS NUMERIC), ", 1, ")")
		case len(n.Args) > 1:
			seq("ROUND(", 0, ", ", 1, ")")
		case d == SQLite:
			seq("CAST(ROUND(", 0, ") AS INTEGER)")
		case d == MySQL:
			seq("CAST(ROUND(", 0, ") AS SIGNED)")
		default:
			seq("CAST(ROUND(CAST(", 0, " AS NUMERIC)) AS BIGINT)")
		}
	case "div":
		switch d {
		case SQLite:
			seq("(CAST(", 0, " AS INTEGER) / CAST(", 1, " AS INTEGER))")
		case MySQL:
			seq("(", 0, " DIV NULLIF(", 1, ", 0))")
		default:
			seq("(CAST(", 0, " AS BIGINT) / NULLIF(CAST(", 1, " AS BIGINT), 0))")
		}
	case "mod":
		switch d {
		case SQLite:
			seq("(CAST(", 0, " AS INTEGER) % CAST(", 1, " AS INTEGER))")
		case MySQL:
			seq("MOD(", 0, ", NULLIF(", 1, ", 0))")
		default:
			seq("MOD(CAST(", 0, " AS BIGINT), NULLIF(CAST(", 1, " AS BIGINT), 0))")
		}
	case "today", "current_date":
		// the date comes from outside as in the code, so that today() means the same everywhere
		r.param(Param{Kind: ParamToday})
	case "current_timestamp":
		r.param(Param{Kind: ParamNow})
	case "year", "month", "day":
		switch d {
		case SQLite:
			seq("CAST(STRFTIME('"+map[string]string{"year": "%Y", "month": "%m", "day": "%d"}[n.Func]+"', ", 0, ") AS INTEGER)")
		case MySQL:
			plain(map[string]string{"year": "YEAR", "month": "MONTH", "day": "DAY"}[n.Func])
		default:
			seq("CAST(EXTRACT("+map[string]string{"year": "YEAR", "month": "MONTH", "day": "DAY"}[n.Func]+" FROM ", 0, ") AS INTEGER)")
		}
	case "adddays", "addmonths", "addyears":
		unit := map[string]string{"adddays": "day", "addmonths": "month", "addyears": "year"}[n.Func]
		switch d {
		case SQLite:
			// 'floor' gives the last day of a shorter month (point 120); SQLite has the modifier since 3.46
			if unit == "day" {
				seq("DATE(", 0, ", CAST(", 1, " AS TEXT) || ' days')")
			} else {
				seq("DATE(", 0, ", CAST(", 1, " AS TEXT) || ' "+unit+"s', 'floor')")
			}
		case MySQL:
			seq("DATE_ADD(", 0, ", INTERVAL ", 1, " "+map[string]string{"day": "DAY", "month": "MONTH", "year": "YEAR"}[unit]+")")
		default:
			seq("CAST(", 0, " + (", 1, ") * INTERVAL '1 "+unit+"' AS DATE)")
		}
	case "date":
		// a date from a year, a month and a day (point 137); for a day that does not exist the engines answer differently: SQLite
		// and MySQL give an empty value, PostgreSQL interrupts the query (a known difference, point 175)
		switch d {
		case SQLite:
			seq("DATE(PRINTF('%04d-%02d-%02d', ", 0, ", ", 1, ", ", 2, "))")
		case MySQL:
			seq("STR_TO_DATE(CONCAT(", 0, ", '-', ", 1, ", '-', ", 2, "), '%Y-%m-%d')")
		default:
			seq("MAKE_DATE(", 0, ", ", 1, ", ", 2, ")")
		}
	case "weekday":
		// the day of the week according to ISO 8601: 1 is Monday, 7 is Sunday
		switch d {
		case SQLite:
			seq("((CAST(STRFTIME('%w', ", 0, ") AS INTEGER) + 6) % 7 + 1)")
		case MySQL:
			seq("(WEEKDAY(", 0, ") + 1)")
		default:
			seq("CAST(EXTRACT(ISODOW FROM ", 0, ") AS INTEGER)")
		}
	case "daysbetween":
		switch d {
		case SQLite:
			seq("CAST(JULIANDAY(DATE(", 1, ")) - JULIANDAY(DATE(", 0, ")) AS INTEGER)")
		case MySQL:
			seq("DATEDIFF(", 1, ", ", 0, ")")
		default:
			seq("(CAST(", 1, " AS DATE) - CAST(", 0, " AS DATE))")
		}
	default:
		r.fail("the function %s", n.Name.Text)
	}
}
