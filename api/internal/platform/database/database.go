// Package database opens the libSQL database. It is the only package that
// knows the driver (docs/decisions/003-sqlite-turso.md).
package database

import (
	"database/sql"
	"fmt"

	"github.com/tursodatabase/libsql-client-go/libsql"
)

// Open prepares a connection pool. An empty token suits a local server.
func Open(url, authToken string) (*sql.DB, error) {
	var options []libsql.Option
	if authToken != "" {
		options = append(options, libsql.WithAuthToken(authToken))
	}
	connector, err := libsql.NewConnector(url, options...)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	return sql.OpenDB(connector), nil
}
