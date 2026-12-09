package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestUnratedTastingMembership(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL is required")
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
	defer func() { db = previousDB; tx.Rollback() }()
	if err := tx.AutoMigrate(&Tea{}, &TeaTasting{}, &TeaRating{}, &User{}, &TastingTea{}); err != nil {
		t.Fatal(err)
	}
	source := fmt.Sprintf("membership-test-%d", time.Now().UnixNano())
	tea := Tea{TeaName: "Unrated", Source: source}
	secondTea := Tea{TeaName: "Second unrated", Source: source}
	for _, record := range []*Tea{&tea, &secondTea} {
		if err := tx.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	router := mux.NewRouter()
	router.HandleFunc("/create-tasting", handleCreateTasting).Methods("POST")
	router.HandleFunc("/tastings", handleTastings).Methods("GET")
	router.HandleFunc("/tastings/{tastingId}/teas", handleAddTeaToTasting).Methods("POST")
	router.HandleFunc("/tastings/{tastingId}/teas/{teaId}", handleUnlinkTeaFromTasting).Methods("DELETE")
	router.HandleFunc("/drop-teas", handleDropTeas).Methods("POST")
	call := func(method, path string, body []byte, want int) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(method, path, bytes.NewReader(body)))
		if response.Code != want {
			t.Fatalf("%s %s got %d want %d: %s", method, path, response.Code, want, response.Body.String())
		}
		return response
	}
	name := fmt.Sprintf("Unrated tasting %d", time.Now().UnixNano())
	missing, _ := json.Marshal(map[string]interface{}{"name": name, "tea_ids": []uint{tea.ID, secondTea.ID + 1000000}})
	call("POST", "/create-tasting", missing, http.StatusNotFound)
	payload, _ := json.Marshal(map[string]interface{}{"name": name, "tea_ids": []uint{secondTea.ID, tea.ID, secondTea.ID}})
	response := call("POST", "/create-tasting", payload, http.StatusCreated)
	var created TeaTasting
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || !slices.Equal(created.TeaIDs, []uint{tea.ID, secondTea.ID}) {
		t.Fatalf("unexpected created tasting: %+v", created)
	}
	call("POST", "/create-tasting", payload, http.StatusConflict)
	checkLinks := func(want int) {
		t.Helper()
		response := call("GET", "/tastings", nil, http.StatusOK)
		var tastings []TeaTasting
		if err := json.Unmarshal(response.Body.Bytes(), &tastings); err != nil {
			t.Fatal(err)
		}
		for _, item := range tastings {
			if item.ID == created.ID {
				if len(item.TeaIDs) != want {
					t.Fatalf("links: got %v want %d", item.TeaIDs, want)
				}
				return
			}
		}
		t.Fatal("created tasting missing")
	}
	checkLinks(2)
	path := fmt.Sprintf("/tastings/%d/teas/%d", created.ID, tea.ID)
	call("DELETE", path, nil, http.StatusOK)
	checkLinks(1)
	addPath := fmt.Sprintf("/tastings/%d/teas", created.ID)
	addPayload, _ := json.Marshal(map[string]uint{"tea_id": tea.ID})
	call("POST", addPath, addPayload, http.StatusCreated)
	call("POST", addPath, addPayload, http.StatusCreated)
	checkLinks(2)
	call("DELETE", path, nil, http.StatusOK)
	checkLinks(1)
	call("POST", "/drop-teas", nil, http.StatusOK)
	checkLinks(0)
}
