package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"service": "b", "status": "ok"})
	})

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		hostname, _ := os.Hostname()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message":   "Hello from Service B",
			"hostname":  hostname,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	log.Println("Service B listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
