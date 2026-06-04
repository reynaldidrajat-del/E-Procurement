package analytics

func mapSpendCube(rows []spendCubeRecord) []SpendCubeRow {
	out := make([]SpendCubeRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, SpendCubeRow{
			SourceID:         row.SourceID,
			SourceType:       row.SourceType,
			ProjectID:        row.ProjectID,
			WBSID:            row.WBSID,
			CostCodeID:       row.CostCodeID,
			Category:         row.Category,
			VendorID:         row.VendorID,
			ContractID:       row.ContractID,
			BuyerID:          row.BuyerID,
			ProcurementRoute: row.ProcurementRoute,
			SpendMonth:       formatMonth(row.SpendMonth),
			Status:           row.Status,
			Amount:           row.Amount,
		})
	}
	return out
}

func mapClassifications(rows []classificationRecord) []ClassificationResponse {
	out := make([]ClassificationResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toClassificationResponse(row))
	}
	return out
}

func mapSavingsPipeline(rows []savingsPipelineRecord) []SavingsPipelineResponse {
	out := make([]SavingsPipelineResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toSavingsPipelineResponse(row))
	}
	return out
}

func mapSavedViews(rows []savedReportViewRecord) []SavedReportViewResponse {
	out := make([]SavedReportViewResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toSavedReportViewResponse(row))
	}
	return out
}

func mapExportJobs(rows []exportJobRecord) []ExportJobResponse {
	out := make([]ExportJobResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toExportJobResponse(row))
	}
	return out
}

func mapFraudBoard(rows []fraudBoardRecord) []FraudBoardItem {
	out := make([]FraudBoardItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, FraudBoardItem(row))
	}
	return out
}

func toClassificationResponse(row classificationRecord) *ClassificationResponse {
	resp := ClassificationResponse(row)
	return &resp
}

func toSavingsPipelineResponse(row savingsPipelineRecord) *SavingsPipelineResponse {
	resp := SavingsPipelineResponse(row)
	return &resp
}

func toSavedReportViewResponse(row savedReportViewRecord) *SavedReportViewResponse {
	resp := SavedReportViewResponse(row)
	return &resp
}

func toScheduledReportResponse(row scheduledReportRecord) *ScheduledReportResponse {
	resp := ScheduledReportResponse(row)
	return &resp
}

func toExportJobResponse(row exportJobRecord) *ExportJobResponse {
	resp := ExportJobResponse(row)
	return &resp
}
