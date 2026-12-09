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

	"github.com/gorilla/mux"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestEditRatingIgnoresBodyID(t *testing.T) {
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

	source := fmt.Sprintf("edit-test-%d", time.Now().UnixNano())
	tea := Tea{TeaName: source, Provider: "Test", Source: source}
	alice := User{Name: source + "-alice"}
	bob := User{Name: source + "-bob"}
	for _, record := range []interface{}{&tea, &alice, &bob} {
		if err := tx.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	aliceRating := TeaRating{TeaID: tea.ID, UserID: alice.ID, Rating: 3}
	bobRating := TeaRating{TeaID: tea.ID, UserID: bob.ID, Rating: 5}
	for _, rating := range []*TeaRating{&aliceRating, &bobRating} {
		if err := tx.Create(rating).Error; err != nil {
			t.Fatal(err)
		}
	}

	router := mux.NewRouter()
	router.HandleFunc("/ratings/{id}", handleEdit).Methods(http.MethodPut)
	body, _ := json.Marshal(map[string]interface{}{"id": bobRating.ID, "user_id": alice.ID, "tea_id": tea.ID, "rating": 1})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodPut, fmt.Sprintf("/ratings/%d", aliceRating.ID), bytes.NewReader(body)))
	if response.Code != http.StatusOK {
		t.Fatalf("got %d: %s", response.Code, response.Body.String())
	}

	var edited, untouched TeaRating
	if err := tx.First(&edited, aliceRating.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.First(&untouched, bobRating.ID).Error; err != nil {
		t.Fatal(err)
	}
	if edited.Rating != 1 {
		t.Fatalf("edited rating: got %v, want 1", edited.Rating)
	}
	if untouched.UserID != bob.ID || untouched.Rating != 5 {
		t.Fatalf("another user's rating changed: %+v", untouched)
	}
}
