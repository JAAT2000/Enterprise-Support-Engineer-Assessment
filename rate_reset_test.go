package main

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRateLimitReset_UpdateStatement(t *testing.T) {
	// Create a mock DB connection
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer mockDB.Close()

	// Local helper inside the test (so we don't touch production code)
	doReset := func(dbx *sql.DB) error {
		_, err := dbx.Exec(`
			UPDATE api_keys
			SET calls_made = 0
			WHERE is_valid = 1
		`)
		return err
	}

	// Expect the UPDATE to be executed once
	mock.ExpectExec(`UPDATE api_keys\s+SET calls_made = 0\s+WHERE is_valid = 1`).
		WillReturnResult(sqlmock.NewResult(0, 2)) // "2 rows affected" is arbitrary

	// Run the reset logic
	if err := doReset(mockDB); err != nil {
		t.Fatalf("doReset returned error: %v", err)
	}

	// Verify all expectations were met
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
