package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

type Tier string

const (
	TierFree Tier = "free"
)

type TierLimits struct {
	RequestsPerMonth int
	RatePerSecond    float64
	IncludeRawSignals bool
}

var tierLimits = map[Tier]TierLimits{
	TierFree: {
		RequestsPerMonth: 100,
		RatePerSecond:    1.0,
		IncludeRawSignals: true,
	},
}

type AuthManager struct {
	mu      sync.RWMutex
	apiKeys map[string]APIKeyEntry
}

type APIKeyEntry struct {
	Key        string
	Tier       Tier
	Active     bool
	CreatedAt  time.Time
	UsageCount int
}

func NewAuthManager() *AuthManager {
	return &AuthManager{
		apiKeys: make(map[string]APIKeyEntry),
	}
}

func (am *AuthManager) ValidateKey(key string) (Tier, bool) {
	am.mu.RLock()
	defer am.mu.RUnlock()
	entry, ok := am.apiKeys[key]
	if !ok || !entry.Active {
		return "", false
	}
	return entry.Tier, true
}

func (am *AuthManager) GenerateKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generating key: %w", err)
	}
	key := "vc_" + hex.EncodeToString(bytes)

	am.mu.Lock()
	defer am.mu.Unlock()
	am.apiKeys[key] = APIKeyEntry{
		Key:       key,
		Tier:      TierFree,
		Active:    true,
		CreatedAt: time.Now(),
	}
	return key, nil
}
