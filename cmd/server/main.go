package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/modibbo04/nlp-entity-extractor/internal/nlp"
)

func main() {
	extractor := nlp.NewExtractor()
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		jsonResp(w, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /v1/extract", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Text == "" {
			http.Error(w, "text required", http.StatusBadRequest)
			return
		}
		jsonResp(w, map[string]any{"entities": extractor.Extract(req.Text)})
	})

	mux.HandleFunc("POST /v1/sentiment", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		jsonResp(w, extractor.Sentiment(req.Text))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8094"
	}
	log.Printf("nlp-entity-extractor on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
