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

	eventType, _ := payload["type"].(string)
	switch eventType {
	case "checkout.session.completed":
		customerID, _ := payload["data"].(map[string]any)["object"].(map[string]any)["customer"].(string)
		if customerID != "" {
			key, err := NewAuthManager().GenerateKey(TierPro)
			if err == nil {
				_ = key
			}
		}
	case "customer.subscription.deleted":
	default:
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
