package main

import (
	"fmt"
	"net/http"
	"time"

	"growlink/internal/shared/config"
)

func runHealthcheck() error {
	client := &http.Client{Timeout: 3 * time.Second}
	url := fmt.Sprintf("http://127.0.0.1:%s/api/v1/health", config.GetEchoPort())
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unhealthy status: %d", resp.StatusCode)
	}
	return nil
}
