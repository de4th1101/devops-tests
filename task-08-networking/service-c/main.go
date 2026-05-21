package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"service": "c", "status": "ok"})
	})

	// Service C tries to call service-a — this should be blocked by network segmentation
	http.HandleFunc("/try-reach-a", func(w http.ResponseWriter, r *http.Request) {
		targetHost := os.Getenv("TARGET_A_HOST")
		if targetHost == "" {
			targetHost = "service-a"
		}
		url := fmt.Sprintf("http://%s:8080/health", targetHost)
		resp, err := http.Get(url)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"reached_a": false,
				"error":     err.Error(),
			})
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"reached_a": true,
			"response":  string(body),
		})
	})

	log.Println("Service C listening on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}
