package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

func SearchProducts(keyword string) ([]ProductDetail, error) {
	ctx := context.Background()

	// Build RPC URL
	baseURL := os.Getenv("SUPABASE_URL")
	rpcURL := fmt.Sprintf("%s/rest/v1/rpc/search_products", baseURL)

	// Params untuk RPC
	params := map[string]interface{}{
		"keyword": keyword,
	}

	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", rpcURL, bytes.NewBuffer(paramsJSON))
	if err != nil {
		return nil, err
	}

	// Set headers
	apiKey := os.Getenv("SUPABASE_ANON_KEY")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", apiKey)

	// Execute request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error calling RPC: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	// Check status
	if resp.StatusCode >= 400 {
		var errorBody map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errorBody)
		log.Printf("RPC error response: %v", errorBody)
		return nil, fmt.Errorf("RPC failed with status: %s", resp.Status)
	}

	// Parse response
	var products []ProductDetail
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		log.Printf("Error parsing results: %v", err)
		return nil, err
	}

	log.Printf("Found %d products for keyword: %s", len(products), keyword)
	return products, nil
}
