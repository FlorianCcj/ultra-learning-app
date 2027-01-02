// Package dbtest gives each test its own migrated database, on the local
// libSQL server started by `make db-up`.
package dbtest

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/tursodatabase/libsql-client-go/libsql"

	"ultra-learning-app/api/migrations"
)

// New creates an empty database, applies the migrations and deletes the
// database when the test ends.
func New(t *testing.T) *sql.DB {
	t.Helper()
	server := getenv("TEST_LIBSQL_URL", "http://127.0.0.1:8090")
	admin := getenv("TEST_LIBSQL_ADMIN_URL", "http://127.0.0.1:8091")
	name := "test-" + strings.ToLower(rand.Text())

	call(t, http.MethodPost, fmt.Sprintf("%s/v1/namespaces/%s/create", admin, name))
	t.Cleanup(func() { call(t, http.MethodDelete, fmt.Sprintf("%s/v1/namespaces/%s", admin, name)) })

	// The server picks the database from the host name. The proxy option sends
	// that name without needing a DNS entry for it.
	connector, err := libsql.NewConnector("http://"+name+".localhost", libsql.WithProxy(server))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	db := sql.OpenDB(connector)
	t.Cleanup(func() { _ = db.Close() })

	provider, err := goose.NewProvider(goose.DialectTurso, db, migrations.FS)
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return db
}

func call(t *testing.T, method, url string) {
	t.Helper()
	// Not t.Context(): it is already canceled when the cleanup runs.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, url, bytes.NewBufferString("{}"))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("local libSQL server unreachable, run `make db-up`: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("%s %s: %s", method, url, response.Status)
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
