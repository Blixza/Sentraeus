// Package main is the entry point for the gateway application.
package main

import (
	"io"
	"maps"
	"net/http"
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

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("Hello, world!"))
	})

	mux.Handle("/{service}/", gateway)

	handler := mux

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
