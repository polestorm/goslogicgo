package sqltext

import "github.com/polestorm/goslogicgo/syntax"

// call zapisuje funkcję wbudowaną tak, żeby na każdym silniku dała wynik ze specyfikacji (pkt 90, 91, 95).
// Zapis dla MySQL i PostgreSQL pochodzi z dokumentacji silników i nie był jeszcze uruchomiony na żywej bazie;
// zapis dla SQLite sprawdza docs/testing.md.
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
	// seq zapisuje szablon: tekst stały przeplatany argumentami o podanych numerach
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
	// plain: ta sama nazwa na każdym silniku, argumenty po przecinku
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
		// data przychodzi z zewnątrz jak w kodzie, żeby today() znaczyło wszędzie to samo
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
			// 'floor' daje ostatni dzień krótszego miesiąca (pkt 120); modyfikator jest w SQLite od 3.46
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
		// data z roku, miesiąca i dnia (pkt 137); dla dnia, którego nie ma, silniki odpowiadają różnie: SQLite
		// i MySQL dają pustą wartość, PostgreSQL przerywa zapytanie (znana różnica, pkt 175)
		switch d {
		case SQLite:
			seq("DATE(PRINTF('%04d-%02d-%02d', ", 0, ", ", 1, ", ", 2, "))")
		case MySQL:
			seq("STR_TO_DATE(CONCAT(", 0, ", '-', ", 1, ", '-', ", 2, "), '%Y-%m-%d')")
		default:
			seq("MAKE_DATE(", 0, ", ", 1, ", ", 2, ")")
		}
	case "weekday":
		// dzień tygodnia według ISO 8601: 1 to poniedziałek, 7 to niedziela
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
