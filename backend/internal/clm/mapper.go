package clm

func mapTemplates(rows []templateRecord) []TemplateResponse {
	responses := make([]TemplateResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, TemplateResponse(row))
	}
	return responses
}

func mapClauses(rows []clauseRecord) []ClauseResponse {
	responses := make([]ClauseResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, ClauseResponse(row))
	}
	return responses
}

func mapContractRequests(rows []contractRequestRecord) []ContractRequestResponse {
	responses := make([]ContractRequestResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toContractRequestResponse(row))
	}
	return responses
}

func mapDocuments(rows []documentRecord) []DocumentResponse {
	responses := make([]DocumentResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toDocumentResponse(row))
	}
	return responses
}

func mapObligations(rows []obligationRecord) []ObligationResponse {
	responses := make([]ObligationResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toObligationResponse(row))
	}
	return responses
}

func mapGuarantees(rows []guaranteeRecord) []GuaranteeResponse {
	responses := make([]GuaranteeResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toGuaranteeResponse(row))
	}
	return responses
}

func toContractRequestResponse(record contractRequestRecord) *ContractRequestResponse {
	response := ContractRequestResponse(record)
	return &response
}

func toDocumentResponse(record documentRecord) *DocumentResponse {
	response := DocumentResponse(record)
	return &response
}

func toReviewResponse(record reviewRecord) *ReviewResponse {
	response := ReviewResponse(record)
	return &response
}

func toSignatureRequestResponse(record signatureRequestRecord) *SignatureRequestResponse {
	response := SignatureRequestResponse(record)
	return &response
}

func toObligationResponse(record obligationRecord) *ObligationResponse {
	return &ObligationResponse{
		ID:             record.ID,
		ContractID:     record.ContractID,
		ObligationType: record.ObligationType,
		Title:          record.Title,
		OwnerUserID:    record.OwnerUserID,
		DueDate:        record.DueDate.Format("2006-01-02"),
		Status:         record.Status,
		CreatedAt:      record.CreatedAt,
		UpdatedAt:      record.UpdatedAt,
	}
}

func toGuaranteeResponse(record guaranteeRecord) *GuaranteeResponse {
	return &GuaranteeResponse{
		ID:              record.ID,
		ContractID:      record.ContractID,
		GuaranteeType:   record.GuaranteeType,
		ProviderName:    record.ProviderName,
		ReferenceNumber: record.ReferenceNumber,
		Amount:          record.Amount,
		ExpiryDate:      record.ExpiryDate.Format("2006-01-02"),
		Status:          record.Status,
		CreatedAt:       record.CreatedAt,
	}
}

func toComplianceCheckResponse(record complianceCheckRecord) *ComplianceCheckResponse {
	response := ComplianceCheckResponse(record)
	return &response
}

func toVariationImpactResponse(record variationImpactRecord) *VariationImpactResponse {
	response := VariationImpactResponse(record)
	return &response
}
