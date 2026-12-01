package httpadapter

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"

	"image-processing-service/internal/domain"
	"image-processing-service/internal/ports"
)

const maxUploadSize = 10 * 1024 * 1024

type ImageHandler struct {
	images ports.ImageUseCase
}

func NewImageHandler(images ports.ImageUseCase) *ImageHandler {
	return &ImageHandler{images: images}
}

func (h *ImageHandler) Upload(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := GetUserID(r.Context())

	r.Body = http.MaxBytesReader(
		w, r.Body, maxUploadSize+1024*1024,
	)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "invalid upload", http.StatusBadRequest)
		return
	}

	defer r.MultipartForm.RemoveAll()

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "image is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(
		io.LimitReader(file, maxUploadSize+1),
	)

	if err != nil || len(data) > maxUploadSize {
		http.Error(w, "invalid image size", http.StatusBadRequest)
		return
	}

	img, err := h.images.Upload(
		r.Context(),
		userID,
		ports.UploadInput{
			Filename: header.Filename,
			Data:     data,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidImage),
			errors.Is(err, domain.ErrUnsupportedFormat):

			http.Error(w, err.Error(), http.StatusBadRequest)

		default:
			slog.Error("upload failed", "error", err)
			http.Error(w, "internal server error",
				http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(img)
}

func (h *ImageHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := GetUserID(r.Context())

	page := 1
	limit := 12

	var err error

	if value := r.URL.Query().Get("page"); value != "" {
		page, err = strconv.Atoi(value)
		if err != nil {
			http.Error(w, "invalid page", http.StatusBadRequest)
			return
		}
	}

	if value := r.URL.Query().Get("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
	}

	images, err := h.images.List(
		r.Context(),
		userID,
		page,
		limit,
	)

	if err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			http.Error(w, "invalid pagination", http.StatusBadRequest)
			return
		}

		slog.Error("list images failed", "error", err)
		http.Error(w, "internal server error",
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]any{
		"images": images,
		"page":   page,
		"limit":  limit,
	})
}

func (h *ImageHandler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := GetUserID(r.Context())
	imageID := r.PathValue("id")

	img, err := h.images.Get(
		r.Context(), userID, imageID,
	)

	if err != nil {
		handleImageError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(img)
}

func (h *ImageHandler) GetFile(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := GetUserID(r.Context())
	imageID := r.PathValue("id")

	file, err := h.images.GetFile(
		r.Context(), userID, imageID,
	)

	if err != nil {
		handleImageError(w, err)
		return
	}

	w.Header().Set(
		"Content-Type", "image/"+file.Format,
	)

	w.Write(file.Data)
}

func (h *ImageHandler) Download(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := GetUserID(r.Context())
	imageID := r.PathValue("id")

	file, err := h.images.GetFile(
		r.Context(),
		userID,
		imageID,
	)

	if err != nil {
		handleImageError(w, err)
		return
	}

	disposition := mime.FormatMediaType(
		"attachment",
		map[string]string{
			"filename": file.Filename,
		},
	)

	w.Header().Set("Content-Type", "image/"+file.Format)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", strconv.Itoa(len(file.Data)))

	w.Write(file.Data)
}

func handleImageError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrImageNotFound):
		http.Error(w, "image not found", http.StatusNotFound)

	case errors.Is(err, domain.ErrInvalidInput):
		http.Error(w, "invalid input", http.StatusBadRequest)

	default:
		slog.Error("image operation failed", "error", err)
		http.Error(w, "internal server error",
			http.StatusInternalServerError)
	}
}
