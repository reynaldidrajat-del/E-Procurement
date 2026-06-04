package bids

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/internal/vendors"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for Bid management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new Bid handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers Bid routes on the given router.
// These routes are nested under /rfqs/{rfqId}/bids
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/rfqs/{rfqId}/bids", func(r chi.Router) {
		r.Post("/", h.SubmitBid)
		r.Get("/", h.ListBids)
		r.Route("/{bidId}", func(r chi.Router) {
			r.Put("/", h.UpdateBid)
			r.Post("/withdraw", h.WithdrawBid)
			r.Post("/clarification", h.PostClarification)
		})
	})
}

// SubmitBid handles POST /api/v1/rfqs/:rfqId/bids
func (h *Handler) SubmitBid(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	// Get vendor ID from context (vendor users have vendor_id)
	vendorID, err := h.getVendorID(r)
	if err != nil {
		response.BadRequest(w, "Vendor ID is required")
		return
	}

	var input SubmitBidInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	confirmation, err := h.service.SubmitBid(r.Context(), rfqID, vendorID, userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, confirmation)
}

// UpdateBid handles PUT /api/v1/rfqs/:rfqId/bids/:bidId
func (h *Handler) UpdateBid(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	bidID, err := h.parseBidID(r)
	if err != nil {
		response.BadRequest(w, "Invalid Bid ID")
		return
	}

	var input UpdateBidInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	bid, err := h.service.UpdateBid(r.Context(), rfqID, bidID, userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, bid)
}

// WithdrawBid handles POST /api/v1/rfqs/:rfqId/bids/:bidId/withdraw
func (h *Handler) WithdrawBid(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	bidID, err := h.parseBidID(r)
	if err != nil {
		response.BadRequest(w, "Invalid Bid ID")
		return
	}

	bid, err := h.service.WithdrawBid(r.Context(), rfqID, bidID, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, bid)
}

// ListBids handles GET /api/v1/rfqs/:rfqId/bids
func (h *Handler) ListBids(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	userType, _ := auth.GetUserType(r.Context())

	// For vendor users, get their vendor ID to filter bids
	var vendorID *uuid.UUID
	if userType == "vendor" {
		vid, vErr := h.getVendorID(r)
		if vErr == nil {
			vendorID = &vid
		}
	}

	bids, err := h.service.ListBids(r.Context(), rfqID, userID, userType, vendorID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, bids)
}

// PostClarification handles POST /api/v1/rfqs/:rfqId/bids/:bidId/clarification
func (h *Handler) PostClarification(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	bidID, err := h.parseBidID(r)
	if err != nil {
		response.BadRequest(w, "Invalid Bid ID")
		return
	}

	var input ClarificationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	clarification, err := h.service.PostClarification(r.Context(), rfqID, bidID, userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, clarification)
}

// --- Helper Methods ---

func (h *Handler) parseRFQID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "rfqId")
	return uuid.Parse(idStr)
}

func (h *Handler) parseBidID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "bidId")
	return uuid.Parse(idStr)
}

func (h *Handler) getVendorID(r *http.Request) (uuid.UUID, error) {
	// Try to get vendor_id from query param (for internal users acting on behalf)
	vendorIDStr := r.URL.Query().Get("vendor_id")
	if vendorIDStr != "" {
		return uuid.Parse(vendorIDStr)
	}
	// Try to get from request header (set by vendor middleware)
	vendorIDStr = r.Header.Get("X-Vendor-ID")
	if vendorIDStr != "" {
		return uuid.Parse(vendorIDStr)
	}
	if vendorID, ok := vendors.GetVendorIDFromContext(r.Context()); ok {
		return vendorID, nil
	}
	return uuid.Nil, errors.New("vendor_id not provided")
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRFQNotFound):
		response.NotFound(w, "RFQ not found")
	case errors.Is(err, ErrRFQNotPublished):
		response.BadRequest(w, "RFQ must be in published status to accept bids")
	case errors.Is(err, ErrBidNotFound):
		response.NotFound(w, "Bid not found")
	case errors.Is(err, ErrBidNotDraft):
		response.BadRequest(w, "Bid must be in draft or submitted status")
	case errors.Is(err, ErrBidNotSubmitted):
		response.BadRequest(w, "Bid must be in submitted status to withdraw")
	case errors.Is(err, ErrDeadlinePassed):
		response.BadRequest(w, "Submission deadline has passed. No modifications allowed.")
	case errors.Is(err, ErrVendorNotInvited):
		response.Forbidden(w, "Vendor is not invited to this RFQ")
	case errors.Is(err, ErrBidAlreadyExists):
		response.Conflict(w, "A bid already exists for this vendor on this RFQ")
	case errors.Is(err, ErrMandatoryFields):
		response.BadRequest(w, "Mandatory fields are missing")
	case errors.Is(err, ErrValidityPeriod):
		response.BadRequest(w, "Validity period must be at least 30 calendar days")
	case errors.Is(err, ErrUnauthorized):
		response.Forbidden(w, "You do not have access to this bid")
	case errors.Is(err, ErrBidLocked):
		response.BadRequest(w, "Bid is locked and cannot be modified")
	case errors.Is(err, ErrEncryptionKeyMissing):
		response.InternalError(w)
	default:
		response.InternalError(w)
	}
}
