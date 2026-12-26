// Package http は record-service の HTTP インターフェースを提供する。
package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
	"uuid"
)

const (
	serviceName      = "record-service"
	readinessTimeout = 2 * time.Second

	statusOK          = "ok"
	statusUnavailable = "unavailable"
)

// Pinger は依存先の疎通確認を抽象化する。
type Pinger interface {
	Ping(ctx context.Context) error
}

type healthResponse struct {
	Status  string            `json:"status"`
	Service string            `json:"service"`
	Checks  map[string]string `json:"checks,omitempty"`
}

// NewRouter はルーティング済みの http.Handler を返す。
func NewRouter(db Pinger, weights WeightService, lifestyles LifestyleService, userID uuid.UUID, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, healthResponse{Status: statusOK, Service: serviceName})
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		defer cancel()

		code, status := http.StatusOK, statusOK
		if err := db.Ping(ctx); err != nil {
			logger.Warn("readiness check failed", "dependency", "database", "error", err)
			code, status = http.StatusServiceUnavailable, statusUnavailable
		}
		writeJSON(w, code, healthResponse{
			Status:  status,
			Service: serviceName,
			Checks:  map[string]string{"database": status},
		})
	})

	h := &recordHandler{weights: weights, lifestyles: lifestyles, userID: userID, logger: logger}
	mux.HandleFunc("POST /weights", h.createWeight)
	mux.HandleFunc("GET /weights", h.listWeights)
	mux.HandleFunc("PUT /lifestyles/{date}", h.putLifestyle)
	mux.HandleFunc("GET /lifestyles/{date}", h.getLifestyle)
	mux.HandleFunc("GET /lifestyles", h.listLifestyles)
	return mux
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	// ヘッダー送信後の書き込み失敗はクライアント切断であり、回復手段がない
	_ = json.NewEncoder(w).Encode(body)
}
