// Package main is the entry point for the gateway application.
package main

import (
	"io"
	"maps"
	"net/http"
	"slices"
	"time"
)

const (
	ReadTimeout  = 10 * time.Second
	WriteTimeout = 10 * time.Second
)

type Gateway struct {
	services map[string]string
	client   *http.Client
}

func NewGateway() *Gateway {
	return &Gateway{
		services: map[string]string{
			"auth":    "http://authservice:8080",
			"project": "http://projectservice:8080",
			"service": "http://monitoringservice:8080",
			"user":    "http://authservice:8080",
		},
		//nolint:exhaustruct
		client: &http.Client{},
	}
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		allowedOrigins := []string{
			"http://localhost:3000",
			"http://localhost:8080",
		}

		if slices.Contains(allowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}

		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Cookie")
		w.Header().Set("Access-Control-Expose-Headers", "Set-Cookie")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)

			return
		}

		next.ServeHTTP(w, r)
	})
}

func (g Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	service := r.PathValue("service")

	baseURL, ok := g.services[service]
	if !ok {
		http.Error(w, "service not found", http.StatusNotFound)

		return
	}

	targetURL := baseURL + r.URL.Path

	req, err := http.NewRequestWithContext(
		r.Context(),
		r.Method,
		targetURL,
		r.Body,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	for key, values := range r.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	resp, err := g.client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	maps.Copy(w.Header(), resp.Header)

	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func main() {
	mux := http.NewServeMux()

	gateway := NewGateway()

	mux.Handle("/{service}/", gateway)

	handler := CORSMiddleware(mux)

	//nolint:exhaustruct
	srv := http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  ReadTimeout,
		WriteTimeout: WriteTimeout,
	}

	err := srv.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
