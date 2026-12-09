package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestTastingsReportCreatedAt(t *testing.T) {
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
	if err := tx.AutoMigrate(&Tea{}, &TeaTasting{}, &TeaRating{}, &User{}, &TastingTea{}); err != nil {
		t.Fatal(err)
	}

	suffix := time.Now().UnixNano()
	legacyName := fmt.Sprintf("legacy-tasting-%d", suffix)
	if err := tx.Exec("INSERT INTO tea_tastings (name, created_at) VALUES (?, NULL)", legacyName).Error; err != nil {
		t.Fatal(err)
	}

	newName := fmt.Sprintf("new-tasting-%d", suffix)
	before := time.Now().Add(-time.Minute)
	body, _ := json.Marshal(map[string]string{"name": newName})
	created := httptest.NewRecorder()
	handleCreateTasting(created, httptest.NewRequest(http.MethodPost, "/create-tasting", bytes.NewReader(body)))
	if created.Code != http.StatusCreated {
		t.Fatalf("create-tasting: got %d: %s", created.Code, created.Body.String())
	}

	response := httptest.NewRecorder()
	handleTastings(response, httptest.NewRequest(http.MethodGet, "/tastings", nil))
	var tastings []map[string]json.RawMessage
	if err := json.Unmarshal(response.Body.Bytes(), &tastings); err != nil {
		t.Fatal(err)
	}
	createdAt := map[string]json.RawMessage{}
	for _, tasting := range tastings {
		var name string
		json.Unmarshal(tasting["name"], &name)
		createdAt[name] = tasting["created_at"]
	}

	if got := string(createdAt[legacyName]); got != "null" {
		t.Fatalf("legacy tasting created_at: got %q, want null", got)
	}
	var stamp time.Time
	if err := json.Unmarshal(createdAt[newName], &stamp); err != nil {
		t.Fatalf("new tasting created_at %q: %v", createdAt[newName], err)
	}
	if stamp.Before(before) || stamp.After(time.Now().Add(time.Minute)) {
		t.Fatalf("new tasting created_at %v is not around now", stamp)
	}
}
