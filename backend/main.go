package main

import (
	"context"
	"errors"
	"log"
	"math/big"
	"net/http"
	"strconv"
	"time"
)

const (
	listenAddr    = ":8080"
	maxZoom       = 1_000_000
	renderTimeout = 15 * time.Second
)

var workerPool = make(chan struct{}, 1)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/tile", handleTile)

	server := &http.Server{
		Addr:         listenAddr,
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Fractal backend listening on %s", listenAddr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}

func handleTile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Query().Get("zoom") == "" {
		http.Error(w, "zoom is required", http.StatusBadRequest)
		return
	}

	zoom, err := strconv.Atoi(r.URL.Query().Get("zoom"))
	if err != nil || zoom < 1 || zoom > maxZoom {
		http.Error(w, "zoom out of range", http.StatusBadRequest)
		return
	}

	size := defaultTileSize
	if sizeStr := r.URL.Query().Get("size"); sizeStr != "" {
		parsed, err := strconv.Atoi(sizeStr)
		if err != nil || (parsed != 256 && parsed != 512) {
			http.Error(w, "invalid size", http.StatusBadRequest)
			return
		}
		size = parsed
	}

	if !acquireWorker() {
		http.Error(w, "renderer is busy", http.StatusServiceUnavailable)
		return
	}
	defer releaseWorker()

	ctx, cancel := context.WithTimeout(r.Context(), renderTimeout)
	defer cancel()

	precision := calcPrecision(zoom)

	centerX, err := parseCoordinate(r.URL.Query().Get("x"), precision, -0.75)
	if err != nil {
		http.Error(w, "invalid x", http.StatusBadRequest)
		return
	}
	centerY, err := parseCoordinate(r.URL.Query().Get("y"), precision, 0)
	if err != nil {
		http.Error(w, "invalid y", http.StatusBadRequest)
		return
	}

	params := RenderParams{
		CenterX:   centerX,
		CenterY:   centerY,
		Zoom:      zoom,
		Size:      size,
		MaxIter:   8192,
		Precision: precision,
	}

	pngBytes, err := RenderTile(ctx, params)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			status = http.StatusGatewayTimeout
		}
		http.Error(w, err.Error(), status)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(pngBytes); err != nil {
		log.Printf("error writing response: %v", err)
	}
}

func acquireWorker() bool {
	select {
	case workerPool <- struct{}{}:
		return true
	default:
		return false
	}
}

func releaseWorker() {
	select {
	case <-workerPool:
	default:
	}
}

func parseCoordinate(raw string, prec uint, fallback float64) (*big.Float, error) {
	bf := new(big.Float).SetPrec(prec)
	if raw == "" {
		return bf.SetFloat64(fallback), nil
	}

	parsed, _, err := big.ParseFloat(raw, 10, prec, big.ToNearestEven)
	if err != nil {
		return nil, err
	}
	return parsed.SetPrec(prec), nil
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.RequestURI(), time.Since(start))
	})
}
