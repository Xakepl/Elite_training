package httpdemo

import (
	"encoding/json"
	"io"
	"net/http"
)

type createTaskRequest struct {
	Title    string `json:"title"`
	Priority int    `json:"priority"`
}

// TODO: реализуйте GET /tasks и POST /tasks по методичке.
func NewHandler(store *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		// TODO: вернуть 200, Content-Type и JSON из store.List().
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(store.List())
	})
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		// TODO: Content-Type, MaxBytesReader, Decoder, EOF, store.Add, ответ 201.
		var input createTaskRequest
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
			return
		}
		decode := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := decode.Decode(&input); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := decode.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "request body must only contain a single JSON object", http.StatusBadRequest)
			return
		}
		if _, err := store.Add(input.Title, input.Priority); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"message":"task created"}`))
	})
	return mux
}
