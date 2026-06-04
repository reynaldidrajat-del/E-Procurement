package suppliercollab

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type purchaseOrderRecord struct {
	ID       uuid.UUID
	VendorID uuid.UUID
}

type poLineRecord struct {
	ID   uuid.UUID
	POID uuid.UUID
}

type lineAcknowledgementRecord struct {
	ID                    uuid.UUID
	POID                  uuid.UUID
	POLineItemID          uuid.UUID
	VendorID              uuid.UUID
	Status                string
	ProposedQuantity      *float64
	ProposedUnitPrice     *float64
	ConfirmedDeliveryDate *time.Time
	Notes                 *string
	CreatedBy             *uuid.UUID
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type serviceNoticeRecord struct {
	ID              uuid.UUID
	POID            uuid.UUID
	VendorID        uuid.UUID
	NoticeType      string
	PlannedDate     *time.Time
	ReferenceNumber *string
	Notes           *string
	Payload         map[string]interface{}
	CreatedBy       *uuid.UUID
	CreatedAt       time.Time
}

type messageRecord struct {
	ID           uuid.UUID
	VendorID     uuid.UUID
	ObjectType   string
	ObjectID     uuid.UUID
	SenderUserID *uuid.UUID
	Message      string
	CreatedAt    time.Time
}

type eventRecord struct {
	ID           uuid.UUID
	VendorID     uuid.UUID
	ObjectType   string
	ObjectID     uuid.UUID
	EventType    string
	EventSummary string
	Payload      map[string]interface{}
	CreatedBy    *uuid.UUID
	CreatedAt    time.Time
}

type eventFilter struct {
	VendorID   *uuid.UUID
	ObjectType string
	ObjectID   *uuid.UUID
	Limit      int32
	Offset     int32
}

type Repository interface {
	GetPurchaseOrder(ctx context.Context, poID uuid.UUID) (*purchaseOrderRecord, error)
	GetPOLineItem(ctx context.Context, lineID uuid.UUID) (*poLineRecord, error)
	UpsertLineAcknowledgement(ctx context.Context, record lineAcknowledgementRecord) (*lineAcknowledgementRecord, error)
	ListLineAcknowledgements(ctx context.Context, poID uuid.UUID) ([]lineAcknowledgementRecord, error)
	CreateServiceNotice(ctx context.Context, record serviceNoticeRecord) (*serviceNoticeRecord, error)
	ListServiceNotices(ctx context.Context, poID uuid.UUID) ([]serviceNoticeRecord, error)
	CreateMessage(ctx context.Context, record messageRecord) (*messageRecord, error)
	ListMessages(ctx context.Context, objectType string, objectID uuid.UUID) ([]messageRecord, error)
	CreateEvent(ctx context.Context, record eventRecord) error
	ListEvents(ctx context.Context, filter eventFilter) ([]eventRecord, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) GetPurchaseOrder(ctx context.Context, poID uuid.UUID) (*purchaseOrderRecord, error) {
	var record purchaseOrderRecord
	err := r.db.QueryRow(ctx, `SELECT id, vendor_id FROM purchase_orders WHERE id = $1`, poID).Scan(&record.ID, &record.VendorID)
	return &record, err
}

func (r *repository) GetPOLineItem(ctx context.Context, lineID uuid.UUID) (*poLineRecord, error) {
	var record poLineRecord
	err := r.db.QueryRow(ctx, `SELECT id, po_id FROM po_line_items WHERE id = $1`, lineID).Scan(&record.ID, &record.POID)
	return &record, err
}

func (r *repository) UpsertLineAcknowledgement(ctx context.Context, record lineAcknowledgementRecord) (*lineAcknowledgementRecord, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO po_line_acknowledgements (
			po_id, po_line_item_id, vendor_id, status, proposed_quantity,
			proposed_unit_price, confirmed_delivery_date, notes, created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (po_line_item_id) DO UPDATE
		SET status = EXCLUDED.status,
			proposed_quantity = EXCLUDED.proposed_quantity,
			proposed_unit_price = EXCLUDED.proposed_unit_price,
			confirmed_delivery_date = EXCLUDED.confirmed_delivery_date,
			notes = EXCLUDED.notes,
			created_by = EXCLUDED.created_by,
			updated_at = NOW()
		RETURNING id, po_id, po_line_item_id, vendor_id, status, proposed_quantity,
			proposed_unit_price, confirmed_delivery_date, notes, created_by, created_at, updated_at
	`, record.POID, record.POLineItemID, record.VendorID, record.Status, numeric(record.ProposedQuantity), numeric(record.ProposedUnitPrice), date(record.ConfirmedDeliveryDate), text(record.Notes), pgUUID(record.CreatedBy))
	return scanLineAcknowledgement(row)
}

func (r *repository) ListLineAcknowledgements(ctx context.Context, poID uuid.UUID) ([]lineAcknowledgementRecord, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, po_id, po_line_item_id, vendor_id, status, proposed_quantity,
			proposed_unit_price, confirmed_delivery_date, notes, created_by, created_at, updated_at
		FROM po_line_acknowledgements
		WHERE po_id = $1
		ORDER BY created_at
	`, poID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]lineAcknowledgementRecord, 0)
	for rows.Next() {
		record, err := scanLineAcknowledgement(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *record)
	}
	return result, rows.Err()
}

func (r *repository) CreateServiceNotice(ctx context.Context, record serviceNoticeRecord) (*serviceNoticeRecord, error) {
	payload, _ := json.Marshal(record.Payload)
	row := r.db.QueryRow(ctx, `
		INSERT INTO supplier_service_notices (
			po_id, vendor_id, notice_type, planned_date, reference_number, notes, payload, created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, po_id, vendor_id, notice_type, planned_date, reference_number, notes, payload, created_by, created_at
	`, record.POID, record.VendorID, record.NoticeType, date(record.PlannedDate), text(record.ReferenceNumber), text(record.Notes), payload, pgUUID(record.CreatedBy))
	return scanServiceNotice(row)
}

func (r *repository) ListServiceNotices(ctx context.Context, poID uuid.UUID) ([]serviceNoticeRecord, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, po_id, vendor_id, notice_type, planned_date, reference_number, notes, payload, created_by, created_at
		FROM supplier_service_notices
		WHERE po_id = $1
		ORDER BY created_at DESC
	`, poID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]serviceNoticeRecord, 0)
	for rows.Next() {
		record, err := scanServiceNotice(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *record)
	}
	return result, rows.Err()
}

func (r *repository) CreateMessage(ctx context.Context, record messageRecord) (*messageRecord, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO supplier_messages (vendor_id, object_type, object_id, sender_user_id, message)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, vendor_id, object_type, object_id, sender_user_id, message, created_at
	`, record.VendorID, record.ObjectType, record.ObjectID, pgUUID(record.SenderUserID), record.Message)
	return scanMessage(row)
}

func (r *repository) ListMessages(ctx context.Context, objectType string, objectID uuid.UUID) ([]messageRecord, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, vendor_id, object_type, object_id, sender_user_id, message, created_at
		FROM supplier_messages
		WHERE object_type = $1 AND object_id = $2
		ORDER BY created_at
	`, objectType, objectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]messageRecord, 0)
	for rows.Next() {
		record, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *record)
	}
	return result, rows.Err()
}

func (r *repository) CreateEvent(ctx context.Context, record eventRecord) error {
	payload, _ := json.Marshal(record.Payload)
	_, err := r.db.Exec(ctx, `
		INSERT INTO supplier_collaboration_events (
			vendor_id, object_type, object_id, event_type, event_summary, payload, created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, record.VendorID, record.ObjectType, record.ObjectID, record.EventType, record.EventSummary, payload, pgUUID(record.CreatedBy))
	return err
}

func (r *repository) ListEvents(ctx context.Context, filter eventFilter) ([]eventRecord, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, vendor_id, object_type, object_id, event_type, event_summary, payload, created_by, created_at
		FROM supplier_collaboration_events
		WHERE ($1::uuid IS NULL OR vendor_id = $1)
			AND ($2 = '' OR object_type = $2)
			AND ($3::uuid IS NULL OR object_id = $3)
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`, nullableUUID(filter.VendorID), filter.ObjectType, nullableUUID(filter.ObjectID), filter.Limit, filter.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]eventRecord, 0)
	for rows.Next() {
		record, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *record)
	}
	return result, rows.Err()
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanLineAcknowledgement(row scanner) (*lineAcknowledgementRecord, error) {
	var record lineAcknowledgementRecord
	var proposedQuantity pgtype.Numeric
	var proposedUnitPrice pgtype.Numeric
	var confirmedDate pgtype.Date
	var notes pgtype.Text
	var createdBy pgtype.UUID
	if err := row.Scan(&record.ID, &record.POID, &record.POLineItemID, &record.VendorID, &record.Status, &proposedQuantity, &proposedUnitPrice, &confirmedDate, &notes, &createdBy, &record.CreatedAt, &record.UpdatedAt); err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	record.ProposedQuantity = numericPtr(proposedQuantity)
	record.ProposedUnitPrice = numericPtr(proposedUnitPrice)
	record.ConfirmedDeliveryDate = datePtr(confirmedDate)
	record.Notes = textPtr(notes)
	record.CreatedBy = uuidPtr(createdBy)
	return &record, nil
}

func scanServiceNotice(row scanner) (*serviceNoticeRecord, error) {
	var record serviceNoticeRecord
	var plannedDate pgtype.Date
	var referenceNumber pgtype.Text
	var notes pgtype.Text
	var payload []byte
	var createdBy pgtype.UUID
	if err := row.Scan(&record.ID, &record.POID, &record.VendorID, &record.NoticeType, &plannedDate, &referenceNumber, &notes, &payload, &createdBy, &record.CreatedAt); err != nil {
		return nil, err
	}
	record.PlannedDate = datePtr(plannedDate)
	record.ReferenceNumber = textPtr(referenceNumber)
	record.Notes = textPtr(notes)
	record.Payload = mapFromJSON(payload)
	record.CreatedBy = uuidPtr(createdBy)
	return &record, nil
}

func scanMessage(row scanner) (*messageRecord, error) {
	var record messageRecord
	var sender pgtype.UUID
	if err := row.Scan(&record.ID, &record.VendorID, &record.ObjectType, &record.ObjectID, &sender, &record.Message, &record.CreatedAt); err != nil {
		return nil, err
	}
	record.SenderUserID = uuidPtr(sender)
	return &record, nil
}

func scanEvent(row scanner) (*eventRecord, error) {
	var record eventRecord
	var payload []byte
	var createdBy pgtype.UUID
	if err := row.Scan(&record.ID, &record.VendorID, &record.ObjectType, &record.ObjectID, &record.EventType, &record.EventSummary, &payload, &createdBy, &record.CreatedAt); err != nil {
		return nil, err
	}
	record.Payload = mapFromJSON(payload)
	record.CreatedBy = uuidPtr(createdBy)
	return &record, nil
}

func pgUUID(value *uuid.UUID) pgtype.UUID {
	if value == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *value, Valid: true}
}

func nullableUUID(value *uuid.UUID) interface{} {
	if value == nil {
		return nil
	}
	return *value
}

func uuidPtr(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	id := uuid.UUID(value.Bytes)
	return &id
}

func text(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}

func textPtr(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func date(value *time.Time) pgtype.Date {
	if value == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *value, Valid: true}
}

func datePtr(value pgtype.Date) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func numeric(value *float64) pgtype.Numeric {
	if value == nil {
		return pgtype.Numeric{}
	}
	var n pgtype.Numeric
	_ = n.Scan(*value)
	return n
}

func numericPtr(value pgtype.Numeric) *float64 {
	if !value.Valid {
		return nil
	}
	converted, err := value.Float64Value()
	if err != nil || !converted.Valid {
		return nil
	}
	return &converted.Float64
}
