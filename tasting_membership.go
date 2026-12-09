package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	headerContentType         = "Content-Type"
	headerTastingMembership   = "X-Tasting-Membership"
	contentTypeJSON           = "application/json"
	msgInvalidTeaID           = "Invalid tea ID"
	msgInvalidTastingID       = "Invalid tasting ID"
	msgTeaNotFound            = "Tea not found"
	msgTastingNotFound        = "Tasting not found"
	msgCouldNotCheckTea       = "Could not check tea"
	msgCouldNotCheckTasting   = "Could not check tasting"
	tastingTeaPairCondition   = "tasting_id = ? AND tea_id = ?"
	tastingTeaMembershipOrder = "tasting_id, tea_id"
)

// TastingTea is independent of ratings so unrated teas stay in a tasting.
type TastingTea struct {
	TastingID uint `json:"tasting_id" gorm:"primaryKey;autoIncrement:false"`
	TeaID     uint `json:"tea_id" gorm:"primaryKey;autoIncrement:false"`
}

func linkTastingTea(tx *gorm.DB, tastingID, teaID uint) error {
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&TastingTea{TastingID: tastingID, TeaID: teaID}).Error
}

// writeLookupError maps a failed First lookup to 404 or 500.
func writeLookupError(w http.ResponseWriter, err error, notFound, failed string) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		http.Error(w, notFound, http.StatusNotFound)
	default:
		http.Error(w, failed, http.StatusInternalServerError)
	}
}

func handleAddTeaToTasting(w http.ResponseWriter, r *http.Request) {
	tastingID, valid := parsePositiveID(mux.Vars(r)["tastingId"])
	if !valid {
		http.Error(w, msgInvalidTastingID, http.StatusBadRequest)
		return
	}
	var request struct {
		TeaID uint `json:"tea_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.TeaID == 0 {
		http.Error(w, msgInvalidTeaID, http.StatusBadRequest)
		return
	}
	var tasting TeaTasting
	if err := db.First(&tasting, tastingID).Error; err != nil {
		writeLookupError(w, err, msgTastingNotFound, msgCouldNotCheckTasting)
		return
	}
	var tea Tea
	if err := db.First(&tea, request.TeaID).Error; err != nil {
		writeLookupError(w, err, msgTeaNotFound, msgCouldNotCheckTea)
		return
	}
	if err := linkTastingTea(db, tastingID, request.TeaID); err != nil {
		http.Error(w, "Failed to add tea", http.StatusInternalServerError)
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]uint{"tasting_id": tastingID, "tea_id": request.TeaID})
}
