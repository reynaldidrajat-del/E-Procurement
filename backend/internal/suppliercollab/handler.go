package suppliercollab

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

type Handler struct {
	service   Service
	validator *validator.Validator
}

func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{service: service, validator: validator}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/purchase-orders/{id}", func(r chi.Router) {
		r.Get("/line-acknowledgements", h.ListLineAcknowledgements)
		r.Post("/line-acknowledgements", h.AcknowledgeLines)
		r.Get("/service-notices", h.ListServiceNotices)
		r.Post("/service-notices", h.CreateServiceNotice)
	})
	r.Route("/supplier-collaboration", func(r chi.Router) {
		r.Get("/timeline", h.ListTimeline)
		r.Get("/messages", h.ListMessages)
		r.Post("/messages", h.CreateMessage)
	})
}

func (h *Handler) AcknowledgeLines(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	poID, err := parseIDParam(r, "id")
	if err != nil {
		response.BadRequest(w, "Invalid purchase order ID")
		return
	}
	var input LineAcknowledgementsInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}
	result, err := h.service.AcknowledgeLines(r.Context(), userID, poID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListLineAcknowledgements(w http.ResponseWriter, r *http.Request) {
	poID, err := parseIDParam(r, "id")
	if err != nil {
		response.BadRequest(w, "Invalid purchase order ID")
		return
	}
	result, err := h.service.ListLineAcknowledgements(r.Context(), poID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateServiceNotice(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	poID, err := parseIDParam(r, "id")
	if err != nil {
		response.BadRequest(w, "Invalid purchase order ID")
		return
	}
	var input ServiceNoticeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}
	result, err := h.service.CreateServiceNotice(r.Context(), userID, poID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListServiceNotices(w http.ResponseWriter, r *http.Request) {
	poID, err := parseIDParam(r, "id")
	if err != nil {
		response.BadRequest(w, "Invalid purchase order ID")
		return
	}
	result, err := h.service.ListServiceNotices(r.Context(), poID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input MessageInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}
	result, err := h.service.CreateMessage(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	objectType := r.URL.Query().Get("object_type")
	objectID, err := uuid.Parse(r.URL.Query().Get("object_id"))
	if objectType == "" || err != nil {
		response.BadRequest(w, "object_type and valid object_id are required")
		return
	}
	result, err := h.service.ListMessages(r.Context(), objectType, objectID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListTimeline(w http.ResponseWriter, r *http.Request) {
	limit := parseInt32(r.URL.Query().Get("limit"), 20)
	offset := parseInt32(r.URL.Query().Get("offset"), 0)
	result, err := h.service.ListTimeline(r.Context(), TimelineInput{
		VendorID:   r.URL.Query().Get("vendor_id"),
		ObjectType: r.URL.Query().Get("object_type"),
		ObjectID:   r.URL.Query().Get("object_id"),
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func parseIDParam(r *http.Request, name string) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, name))
}

func parseInt32(value string, fallback int32) int32 {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return int32(parsed)
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrPurchaseOrderNotFound):
		response.NotFound(w, "Purchase order not found")
	case errors.Is(err, ErrPOLineNotFound):
		response.BadRequest(w, "Purchase order line item not found for this PO")
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, "Invalid supplier collaboration input")
	case errors.Is(err, ErrMessageRequired):
		response.BadRequest(w, "Message is required")
	default:
		response.InternalError(w)
	}
}
