package suppliercollab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrPurchaseOrderNotFound = errors.New("purchase order not found")
	ErrPOLineNotFound        = errors.New("purchase order line item not found")
	ErrInvalidInput          = errors.New("invalid supplier collaboration input")
	ErrMessageRequired       = errors.New("message is required")
)

type LineAcknowledgementInput struct {
	POLineItemID          string   `json:"po_line_item_id" validate:"required,uuid"`
	Status                string   `json:"status" validate:"required,oneof=accepted rejected propose_change"`
	ProposedQuantity      *float64 `json:"proposed_quantity,omitempty" validate:"omitempty,gt=0,lte=999999999.99"`
	ProposedUnitPrice     *float64 `json:"proposed_unit_price,omitempty" validate:"omitempty,gt=0,lte=999999999999.99"`
	ConfirmedDeliveryDate string   `json:"confirmed_delivery_date,omitempty"`
	Notes                 string   `json:"notes,omitempty" validate:"omitempty,max=2000"`
}

type LineAcknowledgementsInput struct {
	Items []LineAcknowledgementInput `json:"items" validate:"required,min=1,max=200,dive"`
}

type ServiceNoticeInput struct {
	NoticeType      string                 `json:"notice_type" validate:"required,oneof=delivery_notice service_entry"`
	PlannedDate     string                 `json:"planned_date" validate:"required"`
	ReferenceNumber string                 `json:"reference_number,omitempty" validate:"omitempty,max=100"`
	Notes           string                 `json:"notes,omitempty" validate:"omitempty,max=2000"`
	Payload         map[string]interface{} `json:"payload,omitempty"`
}

type MessageInput struct {
	VendorID   string `json:"vendor_id" validate:"required,uuid"`
	ObjectType string `json:"object_type" validate:"required,oneof=rfq po contract invoice vendor"`
	ObjectID   string `json:"object_id" validate:"required,uuid"`
	Message    string `json:"message" validate:"required,min=1,max=4000"`
}

type TimelineInput struct {
	VendorID   string
	ObjectType string
	ObjectID   string
	Limit      int32
	Offset     int32
}

type LineAcknowledgementResponse struct {
	ID                    uuid.UUID  `json:"id"`
	POID                  uuid.UUID  `json:"po_id"`
	POLineItemID          uuid.UUID  `json:"po_line_item_id"`
	VendorID              uuid.UUID  `json:"vendor_id"`
	Status                string     `json:"status"`
	ProposedQuantity      *float64   `json:"proposed_quantity,omitempty"`
	ProposedUnitPrice     *float64   `json:"proposed_unit_price,omitempty"`
	ConfirmedDeliveryDate *string    `json:"confirmed_delivery_date,omitempty"`
	Notes                 *string    `json:"notes,omitempty"`
	CreatedBy             *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

type ServiceNoticeResponse struct {
	ID              uuid.UUID              `json:"id"`
	POID            uuid.UUID              `json:"po_id"`
	VendorID        uuid.UUID              `json:"vendor_id"`
	NoticeType      string                 `json:"notice_type"`
	PlannedDate     string                 `json:"planned_date"`
	ReferenceNumber *string                `json:"reference_number,omitempty"`
	Notes           *string                `json:"notes,omitempty"`
	Payload         map[string]interface{} `json:"payload"`
	CreatedBy       *uuid.UUID             `json:"created_by,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
}

type MessageResponse struct {
	ID           uuid.UUID  `json:"id"`
	VendorID     uuid.UUID  `json:"vendor_id"`
	ObjectType   string     `json:"object_type"`
	ObjectID     uuid.UUID  `json:"object_id"`
	SenderUserID *uuid.UUID `json:"sender_user_id,omitempty"`
	Message      string     `json:"message"`
	CreatedAt    time.Time  `json:"created_at"`
}

type EventResponse struct {
	ID           uuid.UUID              `json:"id"`
	VendorID     uuid.UUID              `json:"vendor_id"`
	ObjectType   string                 `json:"object_type"`
	ObjectID     uuid.UUID              `json:"object_id"`
	EventType    string                 `json:"event_type"`
	EventSummary string                 `json:"event_summary"`
	Payload      map[string]interface{} `json:"payload"`
	CreatedBy    *uuid.UUID             `json:"created_by,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
}

type Service interface {
	AcknowledgeLines(ctx context.Context, userID uuid.UUID, poID uuid.UUID, input LineAcknowledgementsInput) ([]LineAcknowledgementResponse, error)
	ListLineAcknowledgements(ctx context.Context, poID uuid.UUID) ([]LineAcknowledgementResponse, error)
	CreateServiceNotice(ctx context.Context, userID uuid.UUID, poID uuid.UUID, input ServiceNoticeInput) (*ServiceNoticeResponse, error)
	ListServiceNotices(ctx context.Context, poID uuid.UUID) ([]ServiceNoticeResponse, error)
	CreateMessage(ctx context.Context, userID uuid.UUID, input MessageInput) (*MessageResponse, error)
	ListMessages(ctx context.Context, objectType string, objectID uuid.UUID) ([]MessageResponse, error)
	ListTimeline(ctx context.Context, input TimelineInput) ([]EventResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) AcknowledgeLines(ctx context.Context, userID uuid.UUID, poID uuid.UUID, input LineAcknowledgementsInput) ([]LineAcknowledgementResponse, error) {
	po, err := s.repo.GetPurchaseOrder(ctx, poID)
	if err != nil {
		return nil, ErrPurchaseOrderNotFound
	}

	responses := make([]LineAcknowledgementResponse, 0, len(input.Items))
	for _, item := range input.Items {
		lineID, err := uuid.Parse(item.POLineItemID)
		if err != nil {
			return nil, ErrInvalidInput
		}
		line, err := s.repo.GetPOLineItem(ctx, lineID)
		if err != nil || line.POID != poID {
			return nil, ErrPOLineNotFound
		}
		confirmedDate, err := parseOptionalDate(item.ConfirmedDeliveryDate)
		if err != nil {
			return nil, ErrInvalidInput
		}
		ack, err := s.repo.UpsertLineAcknowledgement(ctx, lineAcknowledgementRecord{
			POID:                  poID,
			POLineItemID:          line.ID,
			VendorID:              po.VendorID,
			Status:                item.Status,
			ProposedQuantity:      item.ProposedQuantity,
			ProposedUnitPrice:     item.ProposedUnitPrice,
			ConfirmedDeliveryDate: confirmedDate,
			Notes:                 emptyToNil(item.Notes),
			CreatedBy:             &userID,
		})
		if err != nil {
			return nil, fmt.Errorf("saving line acknowledgement: %w", err)
		}
		responses = append(responses, *toLineAcknowledgementResponse(*ack))
	}

	_ = s.recordEvent(ctx, po.VendorID, "po", poID, "po_line_acknowledged", "Supplier responded to purchase order line items", userID, map[string]interface{}{"line_count": len(input.Items)})
	return responses, nil
}

func (s *service) ListLineAcknowledgements(ctx context.Context, poID uuid.UUID) ([]LineAcknowledgementResponse, error) {
	rows, err := s.repo.ListLineAcknowledgements(ctx, poID)
	if err != nil {
		return nil, fmt.Errorf("listing line acknowledgements: %w", err)
	}
	responses := make([]LineAcknowledgementResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toLineAcknowledgementResponse(row))
	}
	return responses, nil
}

func (s *service) CreateServiceNotice(ctx context.Context, userID uuid.UUID, poID uuid.UUID, input ServiceNoticeInput) (*ServiceNoticeResponse, error) {
	po, err := s.repo.GetPurchaseOrder(ctx, poID)
	if err != nil {
		return nil, ErrPurchaseOrderNotFound
	}
	plannedDate, err := parseRequiredDate(input.PlannedDate)
	if err != nil {
		return nil, ErrInvalidInput
	}
	payload := input.Payload
	if payload == nil {
		payload = map[string]interface{}{}
	}
	notice, err := s.repo.CreateServiceNotice(ctx, serviceNoticeRecord{
		POID:            poID,
		VendorID:        po.VendorID,
		NoticeType:      input.NoticeType,
		PlannedDate:     plannedDate,
		ReferenceNumber: emptyToNil(input.ReferenceNumber),
		Notes:           emptyToNil(input.Notes),
		Payload:         payload,
		CreatedBy:       &userID,
	})
	if err != nil {
		return nil, fmt.Errorf("creating service notice: %w", err)
	}
	_ = s.recordEvent(ctx, po.VendorID, "po", poID, input.NoticeType, "Supplier submitted "+input.NoticeType, userID, payload)
	return toServiceNoticeResponse(*notice), nil
}

func (s *service) ListServiceNotices(ctx context.Context, poID uuid.UUID) ([]ServiceNoticeResponse, error) {
	rows, err := s.repo.ListServiceNotices(ctx, poID)
	if err != nil {
		return nil, fmt.Errorf("listing service notices: %w", err)
	}
	responses := make([]ServiceNoticeResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toServiceNoticeResponse(row))
	}
	return responses, nil
}

func (s *service) CreateMessage(ctx context.Context, userID uuid.UUID, input MessageInput) (*MessageResponse, error) {
	vendorID, err := uuid.Parse(input.VendorID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	objectID, err := uuid.Parse(input.ObjectID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	if input.Message == "" {
		return nil, ErrMessageRequired
	}
	message, err := s.repo.CreateMessage(ctx, messageRecord{
		VendorID:     vendorID,
		ObjectType:   input.ObjectType,
		ObjectID:     objectID,
		SenderUserID: &userID,
		Message:      input.Message,
	})
	if err != nil {
		return nil, fmt.Errorf("creating supplier message: %w", err)
	}
	_ = s.recordEvent(ctx, vendorID, input.ObjectType, objectID, "message_posted", "Supplier collaboration message posted", userID, map[string]interface{}{"message_id": message.ID.String()})
	return toMessageResponse(*message), nil
}

func (s *service) ListMessages(ctx context.Context, objectType string, objectID uuid.UUID) ([]MessageResponse, error) {
	rows, err := s.repo.ListMessages(ctx, objectType, objectID)
	if err != nil {
		return nil, fmt.Errorf("listing supplier messages: %w", err)
	}
	responses := make([]MessageResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toMessageResponse(row))
	}
	return responses, nil
}

func (s *service) ListTimeline(ctx context.Context, input TimelineInput) ([]EventResponse, error) {
	if input.Limit <= 0 {
		input.Limit = 20
	}
	if input.Limit > 100 {
		input.Limit = 100
	}
	vendorID := parseOptionalUUID(input.VendorID)
	objectID := parseOptionalUUID(input.ObjectID)
	rows, err := s.repo.ListEvents(ctx, eventFilter{
		VendorID:   vendorID,
		ObjectType: input.ObjectType,
		ObjectID:   objectID,
		Limit:      input.Limit,
		Offset:     input.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("listing supplier timeline: %w", err)
	}
	responses := make([]EventResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toEventResponse(row))
	}
	return responses, nil
}

func (s *service) recordEvent(ctx context.Context, vendorID uuid.UUID, objectType string, objectID uuid.UUID, eventType string, summary string, userID uuid.UUID, payload map[string]interface{}) error {
	if payload == nil {
		payload = map[string]interface{}{}
	}
	return s.repo.CreateEvent(ctx, eventRecord{
		VendorID:     vendorID,
		ObjectType:   objectType,
		ObjectID:     objectID,
		EventType:    eventType,
		EventSummary: summary,
		Payload:      payload,
		CreatedBy:    &userID,
	})
}

func parseRequiredDate(value string) (*time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func parseOptionalDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	return parseRequiredDate(value)
}

func parseOptionalUUID(value string) *uuid.UUID {
	if value == "" {
		return nil
	}
	parsed, err := uuid.Parse(value)
	if err != nil {
		return nil
	}
	return &parsed
}

func emptyToNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func mapFromJSON(raw []byte) map[string]interface{} {
	if len(raw) == 0 {
		return map[string]interface{}{}
	}
	var value map[string]interface{}
	if err := json.Unmarshal(raw, &value); err != nil || value == nil {
		return map[string]interface{}{}
	}
	return value
}
