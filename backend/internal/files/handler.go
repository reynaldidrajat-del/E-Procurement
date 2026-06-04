package files

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/response"
)

const (
	// MaxUploadMemory is the maximum memory used for parsing multipart forms (32 MB).
	MaxUploadMemory int64 = 32 << 20
)

// Handler handles HTTP requests for file operations.
type Handler struct {
	service Service
}

// NewHandler creates a new file handler.
func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

// RegisterRoutes registers file routes on the given chi router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/files", func(r chi.Router) {
		r.Post("/upload", h.Upload)
		r.Get("/{id}/download", h.Download)
		r.Get("/{id}/versions", h.ListVersions)
		r.Get("/{id}/versions/{version}", h.GetVersion)
	})
}

// Upload handles POST /api/v1/files/upload
// Accepts multipart form with "file" field and optional "parent_file_id" for versioning.
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	if err := r.ParseMultipartForm(MaxUploadMemory); err != nil {
		response.BadRequest(w, "Invalid multipart form data")
		return
	}

	// Get the file from the form
	file, header, err := r.FormFile("file")
	if err != nil {
		response.BadRequest(w, "File field 'file' is required")
		return
	}
	defer file.Close()

	// Extract uploader ID from context (set by auth middleware)
	uploaderID := getUploaderIDFromContext(r.Context())
	if uploaderID == uuid.Nil {
		response.Unauthorized(w, "Authentication required")
		return
	}

	// Optional parent_file_id for versioning
	var parentFileID *uuid.UUID
	if parentIDStr := r.FormValue("parent_file_id"); parentIDStr != "" {
		parsed, err := uuid.Parse(parentIDStr)
		if err != nil {
			response.BadRequest(w, "Invalid parent_file_id format")
			return
		}
		parentFileID = &parsed
	}

	// Call service
	result, err := h.service.Upload(r.Context(), file, header, uploaderID, parentFileID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// Download handles GET /api/v1/files/:id/download
// Returns a signed URL for downloading the file.
func (h *Handler) Download(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	fileID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid file ID format")
		return
	}

	result, err := h.service.GetDownloadURL(r.Context(), fileID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// ListVersions handles GET /api/v1/files/:id/versions
// Returns all versions of a file.
func (h *Handler) ListVersions(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	fileID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid file ID format")
		return
	}

	versions, err := h.service.ListVersions(r.Context(), fileID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, versions)
}

// GetVersion handles GET /api/v1/files/:id/versions/:version
// Returns a specific version of a file.
func (h *Handler) GetVersion(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	fileID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid file ID format")
		return
	}

	versionStr := chi.URLParam(r, "version")
	version, err := strconv.ParseInt(versionStr, 10, 32)
	if err != nil || version < 1 {
		response.BadRequest(w, "Invalid version number")
		return
	}

	result, err := h.service.GetVersion(r.Context(), fileID, int32(version))
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrFileNotFound):
		response.NotFound(w, "File not found")
	case errors.Is(err, ErrFileTooLarge):
		response.Error(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "File exceeds the maximum allowed size")
	case errors.Is(err, ErrFileTypeNotAllowed):
		response.BadRequest(w, "File type is not allowed. Allowed types: PDF, JPG, JPEG, PNG, DOC, DOCX, XLS, XLSX")
	case errors.Is(err, ErrFileInfected):
		response.Error(w, http.StatusUnprocessableEntity, "FILE_INFECTED", "File has been quarantined due to detected threat")
	case errors.Is(err, ErrFilePendingScan):
		response.Error(w, http.StatusServiceUnavailable, "FILE_PENDING_SCAN", "File is pending virus scan and not available for download")
	case errors.Is(err, ErrVersionNotFound):
		response.NotFound(w, "File version not found")
	case errors.Is(err, ErrInvalidFileID):
		response.BadRequest(w, "Invalid file ID")
	default:
		log.Error().Err(err).Msg("unexpected file service error")
		response.InternalError(w)
	}
}

// getUploaderIDFromContext extracts the authenticated user ID from the request context.
// This relies on the auth middleware setting the user ID in context.
func getUploaderIDFromContext(ctx context.Context) uuid.UUID {
	if id, ok := auth.GetUserID(ctx); ok {
		return id
	}

	// Check common auth context key patterns
	type contextKey string
	const userIDKey contextKey = "user_id"

	if id, ok := ctx.Value(userIDKey).(uuid.UUID); ok {
		return id
	}

	// Try the audit context key pattern
	type auditContextKey string
	const auditActorIDKey auditContextKey = "audit_actor_id"
	if id, ok := ctx.Value(auditActorIDKey).(uuid.UUID); ok {
		return id
	}

	return uuid.Nil
}
