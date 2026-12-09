package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestDeleteRatingStatusCodes(t *testing.T) {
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

	source := fmt.Sprintf("rating-delete-test-%d", time.Now().UnixNano())
	tea := Tea{TeaName: source, Provider: "Test", Source: source}
	user := User{Name: source}
	for _, record := range []interface{}{&tea, &user} {
		if err := tx.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	rating := TeaRating{TeaID: tea.ID, UserID: user.ID, Rating: 4}
	if err := tx.Create(&rating).Error; err != nil {
		t.Fatal(err)
	}

	router := mux.NewRouter()
	router.HandleFunc("/ratings/{id}", handleDelete).Methods(http.MethodDelete)
	request := func(path string, want int) {
		t.Helper()
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodDelete, path, nil))
		if response.Code != want {
			t.Fatalf("DELETE %s: got %d, want %d: %s", path, response.Code, want, response.Body.String())
		}
	}

	ratingPath := fmt.Sprintf("/ratings/%d", rating.ID)
	request(ratingPath, http.StatusOK)
	request(ratingPath, http.StatusNotFound)
	request("/ratings/not-a-number", http.StatusBadRequest)
	request("/ratings/0", http.StatusBadRequest)
}
