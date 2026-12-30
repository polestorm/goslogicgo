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

// By default the tests of the examples run on SQLite in memory. With the variable SLOGIC_TEST_ENGINE equal to mysql or
// postgresql the same tests run on a live server; the address is given by SLOGIC_TEST_MYSQL (the notation of the driver,
// e.g. root@tcp(127.0.0.1:3306)/) or SLOGIC_TEST_POSTGRES (an address postgres://…/postgres). Every program gets a
// database of its own named slogic_test_…, removed after the test; the tests do not touch other databases.

func liveEngine() string {
	switch e := strings.ToLower(os.Getenv("SLOGIC_TEST_ENGINE")); e {
	case "mysql", "postgresql":
		return e
	}
	return "sqlite"
}

var liveCount atomic.Int64

var liveName = regexp.MustCompile(`[^a-z0-9]+`)

// liveDatabase creates an empty database on the server for one program and returns a connection to it.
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
		// the comparison "=" tells apart upper and lower case and letters with diacritics, as in SQLite and PostgreSQL
		create += " CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_as_cs"
	}
	if _, err := server.Exec(create); err != nil {
		server.Close()
		t.Fatalf("%s: %v", create, err)
	}
	db, err := sql.Open(driver, own)
	t.Cleanup(func() {
		// also when our own database could not be opened: the created database disappears, and the connection to the server is closed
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
