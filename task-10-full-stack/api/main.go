package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	_ "github.com/lib/pq"
)

var (
	db  *sql.DB
	rdb *redis.Client
	ctx = context.Background()
)

func init() {
	var err error

	db, err = sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("db open: %v", err)
	}

	rdb = redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	dbErr := db.PingContext(ctx)
	redisErr := rdb.Ping(ctx).Err()

	status := "ok"
	if dbErr != nil || redisErr != nil {
		status = "degraded"
		w.WriteHeader(503)
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    status,
		"db":        dbErr == nil,
		"redis":     redisErr == nil,
		"timestamp": time.Now().UTC(),
	})
}

func jobsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var body struct {
			Payload string `json:"payload"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", 400)
			return
		}
		if err := rdb.LPush(ctx, "jobs", body.Payload).Err(); err != nil {
			http.Error(w, "queue error", 500)
			return
		}
		w.WriteHeader(202)
		json.NewEncoder(w).Encode(map[string]string{"status": "queued"})
		return
	}

	rows, err := db.QueryContext(ctx, "SELECT id, payload, processed_at FROM jobs ORDER BY id DESC LIMIT 20")
	if err != nil {
		http.Error(w, "db error", 500)
		return
	}
	defer rows.Close()

	type Job struct {
		ID          int        `json:"id"`
		Payload     string     `json:"payload"`
		ProcessedAt *time.Time `json:"processed_at"`
	}
	var jobs []Job
	for rows.Next() {
		var j Job
		rows.Scan(&j.ID, &j.Payload, &j.ProcessedAt)
		jobs = append(jobs, j)
	}
	json.NewEncoder(w).Encode(jobs)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/jobs", jobsHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("API listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
