package main

import (
	"encoding/json"
	"net/http"
)

type BillingManager struct {
	stripeKey string
}

func NewBillingManager(stripeKey string) *BillingManager {
	return &BillingManager{
		stripeKey: stripeKey,
	}
}

func (bm *BillingManager) HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
