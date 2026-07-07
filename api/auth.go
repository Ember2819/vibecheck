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
	TierPro  Tier = "pro"
	TierMetered Tier = "metered"
)

type TierLimits struct {
	RequestsPerMonth int
	RatePerSecond    float64
	IncludeRawSignals bool
}

var tierLimits = map[Tier]TierLimits{
	TierFree: {
		RequestsPerMonth: 20,
		RatePerSecond:    0.1,
		IncludeRawSignals: false,
	},
	TierPro: {
		RequestsPerMonth: 1000,
		RatePerSecond:    1.0,
		IncludeRawSignals: true,
	},
	TierMetered: {
		RequestsPerMonth: 100000,
		RatePerSecond:    10.0,
		IncludeRawSignals: true,
	},
}

type AuthManager struct {
	mu       sync.RWMutex
	apiKeys  map[string]APIKeyEntry
}

type APIKeyEntry struct {
	Key        string
	Tier       Tier
	Active     bool
	CreatedAt  time.Time
	UsageCount int
	MonthlyReset time.Time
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

func (am *AuthManager) GenerateKey(tier Tier) (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generating key: %w", err)
	}
	key := "vc_" + hex.EncodeToString(bytes)

	am.mu.Lock()
	defer am.mu.Unlock()
	am.apiKeys[key] = APIKeyEntry{
		Key:       key,
		Tier:      tier,
		Active:    true,
		CreatedAt: time.Now(),
	}
	return key, nil
}

func (am *AuthManager) IncrementUsage(key string) {
	am.mu.Lock()
	defer am.mu.Unlock()
	if entry, ok := am.apiKeys[key]; ok {
		entry.UsageCount++
		am.apiKeys[key] = entry
	}
}
