package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"uuid"

	"fitlog-v2/record/internal/application/usecase"
	"fitlog-v2/record/internal/domain/entity"
	"fitlog-v2/record/internal/domain/repository"
	"fitlog-v2/record/internal/domain/valueobject"
)

const (
	maxBodyBytes     = 4 << 10
	defaultListLimit = 30
)

// recordHandler は記録APIのハンドラー。
type recordHandler struct {
	weights    WeightService
	lifestyles LifestyleService
	// 認証を導入するPhase 3までは、全リクエストを同じユーザーとして扱う（docs/adr/0006）
	userID uuid.UUID
	logger *slog.Logger
}

type listResponse[T any] struct {
	Items []T `json:"items"`
}

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// decodeJSON は失敗するとエラー応答を書き込み、falseを返す。
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	// 他サイトのフォームからはJSONを送れないため、意図しない登録の防止にもなる
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(dst); err != nil {
		// 元のエラーは入力値を含みうるため、応答にもログにも出さない
		writeError(w, http.StatusBadRequest, "invalid_json", "request body is invalid")
		return false
	}
	return true
}

func parseLimit(r *http.Request) (int, error) {
	s := r.URL.Query().Get("limit")
	if s == "" {
		return defaultListLimit, nil
	}
	limit, err := strconv.Atoi(s)
	if err != nil {
		return 0, usecase.ErrInvalidLimit
	}
	return limit, nil
}

func (h *recordHandler) fail(w http.ResponseWriter, operation string, err error) {
	switch {
	case errors.Is(err, valueobject.ErrInvalidWeight):
		writeError(w, http.StatusBadRequest, "invalid_weight", valueobject.ErrInvalidWeight.Error())
	case errors.Is(err, entity.ErrInvalidMeasuredAt):
		writeError(w, http.StatusBadRequest, "invalid_measured_at", entity.ErrInvalidMeasuredAt.Error())
	case errors.Is(err, valueobject.ErrInvalidLifestyle):
		writeError(w, http.StatusBadRequest, "invalid_lifestyle", valueobject.ErrInvalidLifestyle.Error())
	case errors.Is(err, entity.ErrInvalidDate):
		writeError(w, http.StatusBadRequest, "invalid_date", entity.ErrInvalidDate.Error())
	case errors.Is(err, usecase.ErrInvalidLimit):
		writeError(w, http.StatusBadRequest, "invalid_limit", usecase.ErrInvalidLimit.Error())
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", repository.ErrNotFound.Error())
	default:
		h.logger.Error("request failed", "operation", operation, "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "internal server error")
	}
}

func toListResponse[R, T any](records []R, convert func(R) T) listResponse[T] {
	res := listResponse[T]{Items: make([]T, 0, len(records))}
	for _, record := range records {
		res.Items = append(res.Items, convert(record))
	}
	return res
}

func writeError(w http.ResponseWriter, code int, errorCode, message string) {
	writeJSON(w, code, errorResponse{Code: errorCode, Message: message})
}
