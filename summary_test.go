package main

import (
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

func TestSummaryAveragesRatingsPerTea(t *testing.T) {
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

	source := fmt.Sprintf("summary-test-%d", time.Now().UnixNano())
	tea := Tea{TeaName: source, Provider: "Test", Source: source}
	user := User{Name: source}
	for _, record := range []interface{}{&tea, &user} {
		if err := tx.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, score := range []float64{2, 4} {
		if err := tx.Create(&TeaRating{TeaID: tea.ID, UserID: user.ID, Rating: score, Floral: score * 2}).Error; err != nil {
			t.Fatal(err)
		}
	}

	response := httptest.NewRecorder()
	handleSummary(response, httptest.NewRequest(http.MethodGet, "/summary", nil))
	var summaries []Summary
	if err := json.Unmarshal(response.Body.Bytes(), &summaries); err != nil {
		t.Fatal(err)
	}
	for _, summary := range summaries {
		if summary.TeaName != source {
			continue
		}
		if summary.AvgRating != 3 || summary.AvgFloral != 6 {
			t.Fatalf("got %+v, want avg_rating 3 and avg_floral 6", summary)
		}
		return
	}
	t.Fatalf("summary missing %s: %s", source, response.Body.String())
}
