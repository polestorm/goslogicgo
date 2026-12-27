package runner

import (
	"database/sql"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Testy przykładów biegną domyślnie na SQLite w pamięci. Ze zmienną SLOGIC_TEST_ENGINE równą mysql albo
// postgresql te same testy biegną na żywym serwerze; adres daje SLOGIC_TEST_MYSQL (zapis sterownika, np.
// root@tcp(127.0.0.1:3306)/) albo SLOGIC_TEST_POSTGRES (adres postgres://…/postgres). Każdy program dostaje
// własną bazę o nazwie slogic_test_…, usuwaną po teście; innych baz testy nie dotykają.

func liveEngine() string {
	switch e := strings.ToLower(os.Getenv("SLOGIC_TEST_ENGINE")); e {
	case "mysql", "postgresql":
		return e
	}
	return "sqlite"
}

var liveCount atomic.Int64

var liveName = regexp.MustCompile(`[^a-z0-9]+`)

// liveDatabase zakłada na serwerze pustą bazę dla jednego programu i oddaje połączenie z nią.
func liveDatabase(t *testing.T, engine, example string) *sql.DB {
	t.Helper()
	name := fmt.Sprintf("slogic_test_%s_%d_%d", liveName.ReplaceAllString(strings.ToLower(example), "_"), os.Getpid(), liveCount.Add(1))
	var driver, admin, own string
	switch engine {
	case "mysql":
		cfg, err := mysql.ParseDSN(os.Getenv("SLOGIC_TEST_MYSQL"))
		if err != nil || os.Getenv("SLOGIC_TEST_MYSQL") == "" {
			t.Fatalf("SLOGIC_TEST_MYSQL does not name a server: %v", err)
		}
		cfg.ParseTime = true
		admin = cfg.FormatDSN()
		cfg.DBName = name
		driver, own = "mysql", cfg.FormatDSN()
	case "postgresql":
		admin = os.Getenv("SLOGIC_TEST_POSTGRES")
		if admin == "" {
			t.Fatal("SLOGIC_TEST_POSTGRES does not name a server")
		}
		at := strings.LastIndex(admin, "/")
		rest := ""
		if q := strings.Index(admin[at:], "?"); q >= 0 {
			rest = admin[at+q:]
		}
		driver, own = "pgx", admin[:at+1]+name+rest
	}
	server, err := sql.Open(driver, admin)
	if err != nil {
		t.Fatal(err)
	}
	create := "CREATE DATABASE " + name
	if engine == "mysql" {
		// porównanie „=” rozróżnia wielkość liter i litery ze znakami, jak w SQLite i PostgreSQL
		create += " CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_as_cs"
	}
	if _, err := server.Exec(create); err != nil {
		server.Close()
		t.Fatalf("%s: %v", create, err)
	}
	db, err := sql.Open(driver, own)
	t.Cleanup(func() {
		// także gdy własnej bazy nie udało się otworzyć: założona baza znika, a połączenie z serwerem się zamyka
		if db != nil {
			db.Close()
		}
		if _, err := server.Exec("DROP DATABASE " + name); err != nil {
			t.Errorf("drop %s: %v", name, err)
		}
		server.Close()
	})
	if err != nil {
		t.Fatal(err)
	}
	return db
}
