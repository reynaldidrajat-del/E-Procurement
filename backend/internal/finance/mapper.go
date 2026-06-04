package finance

func mapTaxCodes(rows []taxCodeRecord) []TaxCodeResponse {
	responses := make([]TaxCodeResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, TaxCodeResponse(row))
	}
	return responses
}

func mapTolerances(rows []toleranceRecord) []ToleranceResponse {
	responses := make([]ToleranceResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toToleranceResponse(row))
	}
	return responses
}

func mapDistributions(rows []distributionRecord) []DistributionResponse {
	responses := make([]DistributionResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toDistributionResponse(row))
	}
	return responses
}

func mapPaymentProposals(rows []paymentProposalRecord) []PaymentProposalResponse {
	responses := make([]PaymentProposalResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toPaymentProposalResponse(row))
	}
	return responses
}

func mapPaymentRuns(rows []paymentRunRecord) []PaymentRunResponse {
	responses := make([]PaymentRunResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toPaymentRunResponse(row))
	}
	return responses
}

func mapInvoiceExceptions(rows []invoiceExceptionRecord) []InvoiceExceptionResponse {
	responses := make([]InvoiceExceptionResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, InvoiceExceptionResponse(row))
	}
	return responses
}

func mapIntegrationEvents(rows []integrationEventRecord) []IntegrationEventResponse {
	responses := make([]IntegrationEventResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, IntegrationEventResponse(row))
	}
	return responses
}

func toToleranceResponse(record toleranceRecord) *ToleranceResponse {
	response := ToleranceResponse(record)
	return &response
}

func toDistributionResponse(record distributionRecord) *DistributionResponse {
	response := DistributionResponse(record)
	return &response
}

func toTaxDetailResponse(record taxDetailRecord) *TaxDetailResponse {
	response := TaxDetailResponse(record)
	return &response
}

func toAdjustmentNoteResponse(record adjustmentNoteRecord) *AdjustmentNoteResponse {
	response := AdjustmentNoteResponse(record)
	return &response
}

func toAPPostingResponse(record apPostingRecord) *APPostingResponse {
	response := APPostingResponse(record)
	return &response
}

func toPaymentProposalResponse(record paymentProposalRecord) *PaymentProposalResponse {
	return &PaymentProposalResponse{
		ID:             record.ID,
		ProposalNumber: record.ProposalNumber,
		VendorID:       record.VendorID,
		DueOnOrBefore:  record.DueOnOrBefore.Format("2006-01-02"),
		Status:         record.Status,
		TotalAmount:    record.TotalAmount,
		CreatedBy:      record.CreatedBy,
		CreatedAt:      record.CreatedAt,
	}
}

func toPaymentRunResponse(record paymentRunRecord) *PaymentRunResponse {
	response := PaymentRunResponse(record)
	return &response
}

func toRemittanceResponse(record remittanceRecord) *RemittanceResponse {
	response := RemittanceResponse(record)
	return &response
}
