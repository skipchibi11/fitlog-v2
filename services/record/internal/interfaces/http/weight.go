package http

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/entity"
)

// WeightService は体重記録のユースケース。
type WeightService interface {
	Record(ctx context.Context, userID uuid.UUID, kg float64, measuredAt time.Time) (entity.WeightRecord, error)
	List(ctx context.Context, userID uuid.UUID, limit int) ([]entity.WeightRecord, error)
}

type weightRequest struct {
	WeightKg   float64   `json:"weightKg"`
	MeasuredAt time.Time `json:"measuredAt"`
}

type weightResponse struct {
	ID         uuid.UUID `json:"id"`
	WeightKg   float64   `json:"weightKg"`
	MeasuredAt time.Time `json:"measuredAt"`
}

func (h *recordHandler) createWeight(w http.ResponseWriter, r *http.Request) {
	var req weightRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	record, err := h.weights.Record(r.Context(), h.userID, req.WeightKg, req.MeasuredAt)
	if err != nil {
		h.fail(w, "record weight", err)
		return
	}
	writeJSON(w, http.StatusCreated, toWeightResponse(record))
}

func (h *recordHandler) listWeights(w http.ResponseWriter, r *http.Request) {
	limit, err := parseLimit(r)
	if err != nil {
		h.fail(w, "list weights", err)
		return
	}
	records, err := h.weights.List(r.Context(), h.userID, limit)
	if err != nil {
		h.fail(w, "list weights", err)
		return
	}
	writeJSON(w, http.StatusOK, toListResponse(records, toWeightResponse))
}

func toWeightResponse(r entity.WeightRecord) weightResponse {
	return weightResponse{ID: r.ID, WeightKg: r.Weight.Kg(), MeasuredAt: r.MeasuredAt}
}
