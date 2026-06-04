package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/KnowOneActual/go-mxcheck/src/verifier"
)

// Request contains the email to verify.
type Request struct {
	Email string `json:"email"`
}

// Server wraps the verifier and implements the HTTP API.
type Server struct {
	verifier *verifier.Verifier
}

// NewServer creates a new Server instance.
func NewServer(v *verifier.Verifier) *Server {
	return &Server{verifier: v}
}

// Start runs the HTTP server on the specified port.
func (s *Server) Start(port string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/v1/verify", s.handleVerify)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      s.loggingMiddleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Fprintf(os.Stderr, "Starting API server on port %s...\n", port)
	return srv.ListenAndServe()
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req Request
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.Email == "" {
		http.Error(w, `{"error":"Invalid request payload, 'email' field is required"}`, http.StatusBadRequest)
		return
	}

	res := s.verifier.Verify(r.Context(), req.Email)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Fprintf(os.Stderr, "[API] %s %s took %v\n", r.Method, r.URL.Path, time.Since(start))
	})
}
