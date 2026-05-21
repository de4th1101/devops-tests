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
	targetHost := os.Getenv("TARGET_HOST")
	if targetHost == "" {
		targetHost = "service-b"
	}
	targetPort := os.Getenv("TARGET_PORT")
	if targetPort == "" {
		targetPort = "8081"
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"service": "a", "status": "ok"})
	})

	http.HandleFunc("/call-b", func(w http.ResponseWriter, r *http.Request) {
		url := fmt.Sprintf("http://%s:%s/hello", targetHost, targetPort)
		resp, err := http.Get(url)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to reach service-b at %s: %v", url, err), 502)
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"from":     "service-a",
			"b_says":   string(body),
			"resolved": url,
		})
	})

	log.Println("Service A listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
