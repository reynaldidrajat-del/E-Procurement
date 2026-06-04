package sourcing

func mapTemplates(rows []templateRecord) []TemplateResponse {
	responses := make([]TemplateResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, TemplateResponse(row))
	}
	return responses
}

func toEventResponse(record eventRecord) *EventResponse {
	response := EventResponse(record)
	return &response
}

func toTeamMemberResponse(record teamMemberRecord) *TeamMemberResponse {
	response := TeamMemberResponse(record)
	return &response
}

func toCriteriaResponse(record criteriaRecord) *CriteriaResponse {
	response := CriteriaResponse(record)
	return &response
}

func toAssignmentResponse(record assignmentRecord) *AssignmentResponse {
	response := AssignmentResponse(record)
	return &response
}

func toConflictResponse(record conflictRecord) *ConflictDeclarationResponse {
	response := ConflictDeclarationResponse(record)
	return &response
}

func toBidOpeningResponse(record bidOpeningRecord) *BidOpeningResponse {
	response := BidOpeningResponse(record)
	return &response
}

func toNegotiationRoundResponse(record negotiationRoundRecord) *NegotiationRoundResponse {
	response := NegotiationRoundResponse(record)
	return &response
}

func toAwardRecommendationResponse(record awardRecommendationRecord) *AwardRecommendationResponse {
	response := AwardRecommendationResponse(record)
	return &response
}
