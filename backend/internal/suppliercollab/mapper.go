package suppliercollab

import "time"

func toLineAcknowledgementResponse(record lineAcknowledgementRecord) *LineAcknowledgementResponse {
	return &LineAcknowledgementResponse{
		ID:                    record.ID,
		POID:                  record.POID,
		POLineItemID:          record.POLineItemID,
		VendorID:              record.VendorID,
		Status:                record.Status,
		ProposedQuantity:      record.ProposedQuantity,
		ProposedUnitPrice:     record.ProposedUnitPrice,
		ConfirmedDeliveryDate: formatDate(record.ConfirmedDeliveryDate),
		Notes:                 record.Notes,
		CreatedBy:             record.CreatedBy,
		CreatedAt:             record.CreatedAt,
		UpdatedAt:             record.UpdatedAt,
	}
}

func toServiceNoticeResponse(record serviceNoticeRecord) *ServiceNoticeResponse {
	return &ServiceNoticeResponse{
		ID:              record.ID,
		POID:            record.POID,
		VendorID:        record.VendorID,
		NoticeType:      record.NoticeType,
		PlannedDate:     derefDate(record.PlannedDate),
		ReferenceNumber: record.ReferenceNumber,
		Notes:           record.Notes,
		Payload:         record.Payload,
		CreatedBy:       record.CreatedBy,
		CreatedAt:       record.CreatedAt,
	}
}

func toMessageResponse(record messageRecord) *MessageResponse {
	return &MessageResponse{
		ID:           record.ID,
		VendorID:     record.VendorID,
		ObjectType:   record.ObjectType,
		ObjectID:     record.ObjectID,
		SenderUserID: record.SenderUserID,
		Message:      record.Message,
		CreatedAt:    record.CreatedAt,
	}
}

func toEventResponse(record eventRecord) *EventResponse {
	return &EventResponse{
		ID:           record.ID,
		VendorID:     record.VendorID,
		ObjectType:   record.ObjectType,
		ObjectID:     record.ObjectID,
		EventType:    record.EventType,
		EventSummary: record.EventSummary,
		Payload:      record.Payload,
		CreatedBy:    record.CreatedBy,
		CreatedAt:    record.CreatedAt,
	}
}

func formatDate(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format("2006-01-02")
	return &formatted
}

func derefDate(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02")
}
