package health

import (
	"context"
	"database/sql"
	"fmt"

	"ultra-learning-app/api/internal/features/health/healthdb"
)

// SQLRepository reads the state of the database.
type SQLRepository struct {
	queries *healthdb.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{queries: healthdb.New(db)}
}

// Ping runs a real query: an open connection does not prove the database answers.
func (r *SQLRepository) Ping(ctx context.Context) error {
	if _, err := r.queries.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}
	return nil
}
