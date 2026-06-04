package suppliercollab

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeRepository struct {
	purchaseOrders map[uuid.UUID]purchaseOrderRecord
	lineItems      map[uuid.UUID]poLineRecord
	acks           []lineAcknowledgementRecord
	serviceNotices []serviceNoticeRecord
	messages       []messageRecord
	events         []eventRecord
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		purchaseOrders: make(map[uuid.UUID]purchaseOrderRecord),
		lineItems:      make(map[uuid.UUID]poLineRecord),
	}
}

func (r *fakeRepository) GetPurchaseOrder(_ context.Context, poID uuid.UUID) (*purchaseOrderRecord, error) {
	record, ok := r.purchaseOrders[poID]
	if !ok {
		return nil, errors.New("not found")
	}
	return &record, nil
}

func (r *fakeRepository) GetPOLineItem(_ context.Context, lineID uuid.UUID) (*poLineRecord, error) {
	record, ok := r.lineItems[lineID]
	if !ok {
		return nil, errors.New("not found")
	}
	return &record, nil
}

func (r *fakeRepository) UpsertLineAcknowledgement(_ context.Context, record lineAcknowledgementRecord) (*lineAcknowledgementRecord, error) {
	record.ID = uuid.New()
	record.CreatedAt = time.Now()
	record.UpdatedAt = record.CreatedAt
	r.acks = append(r.acks, record)
	return &record, nil
}

func (r *fakeRepository) ListLineAcknowledgements(_ context.Context, poID uuid.UUID) ([]lineAcknowledgementRecord, error) {
	result := make([]lineAcknowledgementRecord, 0)
	for _, record := range r.acks {
		if record.POID == poID {
			result = append(result, record)
		}
	}
	return result, nil
}

func (r *fakeRepository) CreateServiceNotice(_ context.Context, record serviceNoticeRecord) (*serviceNoticeRecord, error) {
	record.ID = uuid.New()
	record.CreatedAt = time.Now()
	r.serviceNotices = append(r.serviceNotices, record)
	return &record, nil
}

func (r *fakeRepository) ListServiceNotices(_ context.Context, poID uuid.UUID) ([]serviceNoticeRecord, error) {
	result := make([]serviceNoticeRecord, 0)
	for _, record := range r.serviceNotices {
		if record.POID == poID {
			result = append(result, record)
		}
	}
	return result, nil
}

func (r *fakeRepository) CreateMessage(_ context.Context, record messageRecord) (*messageRecord, error) {
	record.ID = uuid.New()
	record.CreatedAt = time.Now()
	r.messages = append(r.messages, record)
	return &record, nil
}

func (r *fakeRepository) ListMessages(_ context.Context, objectType string, objectID uuid.UUID) ([]messageRecord, error) {
	result := make([]messageRecord, 0)
	for _, record := range r.messages {
		if record.ObjectType == objectType && record.ObjectID == objectID {
			result = append(result, record)
		}
	}
	return result, nil
}

func (r *fakeRepository) CreateEvent(_ context.Context, record eventRecord) error {
	record.ID = uuid.New()
	record.CreatedAt = time.Now()
	r.events = append(r.events, record)
	return nil
}

func (r *fakeRepository) ListEvents(_ context.Context, filter eventFilter) ([]eventRecord, error) {
	result := make([]eventRecord, 0)
	for _, record := range r.events {
		if filter.VendorID != nil && record.VendorID != *filter.VendorID {
			continue
		}
		if filter.ObjectType != "" && record.ObjectType != filter.ObjectType {
			continue
		}
		if filter.ObjectID != nil && record.ObjectID != *filter.ObjectID {
			continue
		}
		result = append(result, record)
	}
	return result, nil
}

func TestAcknowledgeLinesUsesPOVendorAndRecordsEvent(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	userID := uuid.New()
	poID := uuid.New()
	lineID := uuid.New()
	vendorID := uuid.New()
	quantity := 12.5

	repo.purchaseOrders[poID] = purchaseOrderRecord{ID: poID, VendorID: vendorID}
	repo.lineItems[lineID] = poLineRecord{ID: lineID, POID: poID}

	result, err := svc.AcknowledgeLines(context.Background(), userID, poID, LineAcknowledgementsInput{
		Items: []LineAcknowledgementInput{
			{
				POLineItemID:          lineID.String(),
				Status:                "propose_change",
				ProposedQuantity:      &quantity,
				ConfirmedDeliveryDate: "2026-06-15",
				Notes:                 "Split delivery requested",
			},
		},
	})
	if err != nil {
		t.Fatalf("expected acknowledgement to succeed: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected one acknowledgement, got %d", len(result))
	}
	if result[0].VendorID != vendorID {
		t.Fatalf("expected vendor %s, got %s", vendorID, result[0].VendorID)
	}
	if result[0].ConfirmedDeliveryDate == nil || *result[0].ConfirmedDeliveryDate != "2026-06-15" {
		t.Fatalf("expected confirmed delivery date to be preserved, got %v", result[0].ConfirmedDeliveryDate)
	}
	if len(repo.events) != 1 {
		t.Fatalf("expected one collaboration event, got %d", len(repo.events))
	}
	if repo.events[0].EventType != "po_line_acknowledged" {
		t.Fatalf("expected po_line_acknowledged event, got %s", repo.events[0].EventType)
	}
}

func TestAcknowledgeLinesRejectsLineFromAnotherPO(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	poID := uuid.New()
	otherPOID := uuid.New()
	lineID := uuid.New()

	repo.purchaseOrders[poID] = purchaseOrderRecord{ID: poID, VendorID: uuid.New()}
	repo.lineItems[lineID] = poLineRecord{ID: lineID, POID: otherPOID}

	_, err := svc.AcknowledgeLines(context.Background(), uuid.New(), poID, LineAcknowledgementsInput{
		Items: []LineAcknowledgementInput{
			{POLineItemID: lineID.String(), Status: "accepted"},
		},
	})
	if !errors.Is(err, ErrPOLineNotFound) {
		t.Fatalf("expected ErrPOLineNotFound, got %v", err)
	}
	if len(repo.acks) != 0 {
		t.Fatalf("expected no acknowledgements to be saved, got %d", len(repo.acks))
	}
}

func TestCreateServiceNoticeUsesPOVendorAndRecordsEvent(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	userID := uuid.New()
	poID := uuid.New()
	vendorID := uuid.New()

	repo.purchaseOrders[poID] = purchaseOrderRecord{ID: poID, VendorID: vendorID}

	notice, err := svc.CreateServiceNotice(context.Background(), userID, poID, ServiceNoticeInput{
		NoticeType:      "delivery_notice",
		PlannedDate:     "2026-06-20",
		ReferenceNumber: "DN-001",
		Notes:           "Ready to deliver",
	})
	if err != nil {
		t.Fatalf("expected service notice to succeed: %v", err)
	}
	if notice.VendorID != vendorID {
		t.Fatalf("expected vendor %s, got %s", vendorID, notice.VendorID)
	}
	if notice.PlannedDate != "2026-06-20" {
		t.Fatalf("expected planned date to be preserved, got %s", notice.PlannedDate)
	}
	if len(repo.events) != 1 {
		t.Fatalf("expected one collaboration event, got %d", len(repo.events))
	}
	if repo.events[0].EventType != "delivery_notice" {
		t.Fatalf("expected delivery_notice event, got %s", repo.events[0].EventType)
	}
}
