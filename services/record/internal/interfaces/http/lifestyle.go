package http

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"fitlog-v2/record/internal/domain/entity"
	"fitlog-v2/record/internal/domain/valueobject"
)

// LifestyleService は生活習慣の記録のユースケース。
type LifestyleService interface {
	Save(ctx context.Context, userID uuid.UUID, date time.Time, lifestyle valueobject.Lifestyle) (entity.LifestyleRecord, error)
	Get(ctx context.Context, userID uuid.UUID, date time.Time) (entity.LifestyleRecord, error)
	List(ctx context.Context, userID uuid.UUID, limit int) ([]entity.LifestyleRecord, error)
}

type lifestyleRequest struct {
	Exercise valueobject.Level      `json:"exercise"`
	Meal     valueobject.Level      `json:"meal"`
	Sleep    valueobject.Level      `json:"sleep"`
	Snack    valueobject.SnackLevel `json:"snack"`
	Stress   valueobject.Level      `json:"stress"`
}

type lifestyleResponse struct {
	Date string `json:"date"`
	lifestyleRequest
}

func (h *recordHandler) putLifestyle(w http.ResponseWriter, r *http.Request) {
	date, err := parseDate(r)
	if err != nil {
		h.fail(w, "save lifestyle", err)
		return
	}
	var req lifestyleRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	record, err := h.lifestyles.Save(r.Context(), h.userID, date, valueobject.Lifestyle(req))
	if err != nil {
		h.fail(w, "save lifestyle", err)
		return
	}
	writeJSON(w, http.StatusOK, toLifestyleResponse(record))
}

func (h *recordHandler) getLifestyle(w http.ResponseWriter, r *http.Request) {
	date, err := parseDate(r)
	if err != nil {
		h.fail(w, "get lifestyle", err)
		return
	}
	record, err := h.lifestyles.Get(r.Context(), h.userID, date)
	if err != nil {
		h.fail(w, "get lifestyle", err)
		return
	}
	writeJSON(w, http.StatusOK, toLifestyleResponse(record))
}

func (h *recordHandler) listLifestyles(w http.ResponseWriter, r *http.Request) {
	limit, err := parseLimit(r)
	if err != nil {
		h.fail(w, "list lifestyles", err)
		return
	}
	records, err := h.lifestyles.List(r.Context(), h.userID, limit)
	if err != nil {
		h.fail(w, "list lifestyles", err)
		return
	}
	writeJSON(w, http.StatusOK, toListResponse(records, toLifestyleResponse))
}

func parseDate(r *http.Request) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, r.PathValue("date"))
	if err != nil {
		return time.Time{}, entity.ErrInvalidDate
	}
	return date, nil
}

func toLifestyleResponse(r entity.LifestyleRecord) lifestyleResponse {
	return lifestyleResponse{Date: r.Date.Format(time.DateOnly), lifestyleRequest: lifestyleRequest(r.Lifestyle)}
}
