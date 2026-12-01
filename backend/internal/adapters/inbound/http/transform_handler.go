package httpadapter

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"image-processing-service/internal/domain"
	"image-processing-service/internal/ports"
)

type TransformHandler struct {
	service ports.TransformUseCase
}

func NewTransformHandler(
	service ports.TransformUseCase,
) *TransformHandler {
	return &TransformHandler{
		service: service,
	}
}

type TransformRequest struct {
	Transformations ports.TransformInput `json:"transformations"`
}

func (h *TransformHandler) Submit(
	w http.ResponseWriter,
	r *http.Request,
) {

	userID := GetUserID(r.Context())
	imageID := r.PathValue("id")

	var req TransformRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	job, err := h.service.Submit(
		r.Context(),
		userID,
		imageID,
		req.Transformations,
	)

	if err != nil {
		if errors.Is(err, domain.ErrQueueFull) {
			http.Error(w, "job queue is full",
				http.StatusServiceUnavailable)
			return
		}

		handleImageError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)

	json.NewEncoder(w).Encode(map[string]any{
		"job_id": job.ID,
		"status": job.Status,
	})
}

func (h *TransformHandler) GetJob(
	w http.ResponseWriter,
	r *http.Request,
) {

	userID := GetUserID(r.Context())
	jobID := r.PathValue("id")

	job, err := h.service.GetJob(
		r.Context(), userID, jobID,
	)

	if err != nil {
		if errors.Is(err, domain.ErrJobNotFound) {
			http.Error(w, "job not found",
				http.StatusNotFound)
			return
		}

		slog.Error("get job failed", "error", err)

		http.Error(w, "internal server error",
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]any{
		"job_id":          job.ID,
		"status":          job.Status,
		"result_image_id": job.ResultImageID,
	})
}