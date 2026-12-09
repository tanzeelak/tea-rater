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

func TestDashboardReturnsRatingsPerUserForAdmin(t *testing.T) {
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

	source := fmt.Sprintf("dashboard-test-%d", time.Now().UnixNano())
	admin := User{Name: "admin"}
	if err := tx.Where(User{Name: "admin"}).FirstOrCreate(&admin).Error; err != nil {
		t.Fatal(err)
	}
	rater := User{Name: source + "-rater"}
	idle := User{Name: source + "-idle"}
	firstTea := Tea{TeaName: "First", Provider: "Test", Source: source}
	secondTea := Tea{TeaName: "Second", Provider: "Test", Source: source}
	for _, record := range []interface{}{&rater, &idle, &firstTea, &secondTea} {
		if err := tx.Create(record).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, tea := range []Tea{firstTea, secondTea} {
		if err := tx.Create(&TeaRating{UserID: rater.ID, TeaID: tea.ID, Rating: 4}).Error; err != nil {
			t.Fatal(err)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	request.Header.Set("Authorization", fmt.Sprintf("user-%d", admin.ID))
	response := httptest.NewRecorder()
	handleDashboard(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("got %d: %s", response.Code, response.Body.String())
	}
	var stats []DashboardUserStats
	if err := json.Unmarshal(response.Body.Bytes(), &stats); err != nil {
		t.Fatalf("body %q: %v", response.Body.String(), err)
	}
	counts := map[uint]int64{}
	for _, row := range stats {
		counts[row.UserID] = row.RatingsCount
	}
	if counts[rater.ID] != 2 {
		t.Fatalf("rater ratings_count: got %d, want 2 in %+v", counts[rater.ID], stats)
	}
	if count, ok := counts[idle.ID]; !ok || count != 0 {
		t.Fatalf("idle user missing or wrong in %+v", stats)
	}
}
