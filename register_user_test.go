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

func TestRegisterUserRejectsBlankAndDuplicateNames(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL is required for database-backed handler tests")
	}
	connection, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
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

	register := func(name string, want int) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"name": name})
		response := httptest.NewRecorder()
		// A rejected insert aborts the test transaction, so roll back to a savepoint as a real request would.
		tx.SavePoint("register")
		handleRegisterUser(response, httptest.NewRequest(http.MethodPost, "/register-user", bytes.NewReader(body)))
		if response.Code != want {
			t.Fatalf("register %q: got %d, want %d: %s", name, response.Code, want, response.Body.String())
		}
		if want != http.StatusCreated {
			tx.RollbackTo("register")
		}
	}

	name := fmt.Sprintf("register-test-%d", time.Now().UnixNano())
	register("   ", http.StatusBadRequest)
	register(name, http.StatusCreated)
	register("  "+name+"  ", http.StatusConflict)

	var count int64
	if err := tx.Model(&User{}).Where("name = ?", name).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("users named %s: got %d, want 1 (err %v)", name, count, err)
	}
}
