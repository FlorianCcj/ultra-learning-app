package health_test

import (
	"testing"

	"ultra-learning-app/api/internal/features/health"
	"ultra-learning-app/api/internal/platform/database/dbtest"
)

func TestPingAnswersOnMigratedDatabase(t *testing.T) {
	if err := health.NewSQLRepository(dbtest.New(t)).Ping(t.Context()); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}
}

func TestPingFailsOnClosedDatabase(t *testing.T) {
	db := dbtest.New(t)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := health.NewSQLRepository(db).Ping(t.Context()); err == nil {
		t.Error("Ping() error = nil, want an error")
	}
}
