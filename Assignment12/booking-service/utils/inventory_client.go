package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type ReserveResponse struct {
	Message        string  `json:"message"`
	ItemType       string  `json:"item_type"`
	ItemID         string  `json:"item_id"`
	ItemName       string  `json:"item_name"`
	UnitPrice      float64 `json:"unit_price"`
	RemainingQuota int     `json:"remaining_quota"`
}

type InventoryError struct {
	StatusCode int
	Message    string
}

func (e *InventoryError) Error() string {
	return e.Message
}

var httpClient = &http.Client{Timeout: 5 * time.Second}

func getInventoryConfig() (string, string) {
	baseURL := os.Getenv("INVENTORY_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8082"
	}
	internalKey := os.Getenv("INTERNAL_API_KEY")
	if internalKey == "" {
		internalKey = "traveloka-internal-secret"
	}
	return baseURL, internalKey
}

func ReserveInventory(ctx context.Context, itemType, itemID string, quantity int) (*ReserveResponse, error) {
	baseURL, internalKey := getInventoryConfig()
	payload, _ := json.Marshal(map[string]any{
		"item_type": itemType,
		"item_id":   itemID,
		"quantity":  quantity,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/v1/internal/inventory/reserve", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Key", internalKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &errBody)
		msg := errBody.Error
		if msg == "" {
			msg = fmt.Sprintf("inventory-service returned status %d", resp.StatusCode)
		}
		return nil, &InventoryError{StatusCode: resp.StatusCode, Message: msg}
	}

	var result ReserveResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func ReleaseInventory(ctx context.Context, itemType, itemID string, quantity int) error {
	baseURL, internalKey := getInventoryConfig()
	payload, _ := json.Marshal(map[string]any{
		"item_type": itemType,
		"item_id":   itemID,
		"quantity":  quantity,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/v1/internal/inventory/release", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Key", internalKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("release inventory failed with status %d", resp.StatusCode)
	}
	return nil
}
