package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestHandleAuditLogs_MaskedKeysOnly(t *testing.T) {
	// Swap global db with a mock DB for the duration of the test.
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer mockDB.Close()
	db = mockDB

	// Mock rows returned by the view: id, api_key (masked), endpoint, response_code, response_time_ms, timestamp
	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"id", "api_key", "endpoint", "response_code", "response_time_ms", "timestamp",
	}).AddRow(1, "key_ABC...", "/api/export", 200, 120, now).
		AddRow(2, "key_DEF...", "/api/audit", 200, 85, now)

	// Expect the exact SELECT against the view.
	mock.ExpectQuery(`SELECT\s+id,\s+api_key,\s+endpoint,\s+response_code,\s+response_time_ms,\s+timestamp\s+FROM\s+masked_audit_logs\s+ORDER BY\s+timestamp\s+DESC`).
		WillReturnRows(rows)

	req := httptest.NewRequest("GET", "/api/audit", nil)
	// We call the handler directly (bypassing auth middleware for unit test)
	rr := httptest.NewRecorder()

	handleAuditLogs(rr, req)

	if rr.Code != 200 {
		t.Fatalf("expected 200, got %d, body: %s", rr.Code, rr.Body.String())
	}

	var got []struct {
		ID             int       `json:"id"`
		APIKey         string    `json:"api_key"`
		Endpoint       string    `json:"endpoint"`
		ResponseCode   int       `json:"response_code"`
		ResponseTimeMs int       `json:"response_time_ms"`
		Timestamp      time.Time `json:"timestamp"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON: %v; body=%s", err, rr.Body.String())
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 logs, got %d", len(got))
	}
	for _, item := range got {
		if len(item.APIKey) < 9 || item.APIKey[len(item.APIKey)-3:] != "..." {
			t.Fatalf("api_key not masked properly: %q", item.APIKey)
		}
		// Ensure no full keys sneaked through
		if item.APIKey == "key_ABC123" || item.APIKey == "key_DEF456" {
			t.Fatalf("raw API key leaked: %q", item.APIKey)
		}
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
