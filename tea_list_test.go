package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestTeaListsReturnArraysAndRejectInvalidUser(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL is required for database-backed handler tests")
	}
	connection, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	tx := connection.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	previousDB := db
	db = tx
	defer func() {
		db = previousDB
		tx.Rollback()
	}()
	if err := tx.AutoMigrate(&Tea{}, &TeaTasting{}, &TeaRating{}, &User{}); err != nil {
		t.Fatal(err)
	}
	for _, model := range []interface{}{&TeaRating{}, &Tea{}} {
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(model).Error; err != nil {
			t.Fatal(err)
		}
	}

	call := func(handler http.HandlerFunc, path string, wantCode int, wantBody string) {
		t.Helper()
		response := httptest.NewRecorder()
		handler(response, httptest.NewRequest(http.MethodGet, path, nil))
		body := strings.TrimSpace(response.Body.String())
		if response.Code != wantCode || body != wantBody {
			t.Fatalf("GET %s: got %d %q, want %d %q", path, response.Code, body, wantCode, wantBody)
		}
	}

	call(handleAllTeas, "/all-teas", http.StatusOK, "[]")
	call(handleTeas, "/teas?user_id=1", http.StatusOK, "[]")
	for _, userID := range []string{"abc", "0", ""} {
		call(handleTeas, fmt.Sprintf("/teas?user_id=%s", userID), http.StatusBadRequest, "user_id must be a positive integer")
	}
}
