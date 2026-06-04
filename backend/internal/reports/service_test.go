package reports

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

// --- Mock Repository ---

type mockRepository struct {
	prPending       int64
	rfqActive       int64
	rfqOverdue      int64
	vendorRate      float64
	poPending       int64
	invoicePending  int64
	docExpiry       int64
	budgetSummary   *ProjectBudgetSummary
	invoiceAging    *InvoiceAging
	contractBalance float64
	voValue         float64
	retention       float64
	schedVariance   int
	projValues      []ProjectValue
	catValues       []CategoryValue
	costSavings     float64
	directRatio     float64
	singleRatio     float64
	vendorConc      []VendorConcentration
	top10           []TopVendor
	cycleTime       float64
	fraudCount      int64
	returnErr       error
}

func (m *mockRepository) GetPRPendingCount(ctx context.Context) (int64, error) {
	return m.prPending, m.returnErr
}
func (m *mockRepository) GetRFQActiveCount(ctx context.Context) (int64, error) {
	return m.rfqActive, m.returnErr
}
func (m *mockRepository) GetRFQOverdueCount(ctx context.Context) (int64, error) {
	return m.rfqOverdue, m.returnErr
}
func (m *mockRepository) GetVendorResponseRate(ctx context.Context) (float64, error) {
	return m.vendorRate, m.returnErr
}
func (m *mockRepository) GetPOPendingCount(ctx context.Context) (int64, error) {
	return m.poPending, m.returnErr
}
func (m *mockRepository) GetInvoicePendingCount(ctx context.Context) (int64, error) {
	return m.invoicePending, m.returnErr
}
func (m *mockRepository) GetDocumentExpiryCount(ctx context.Context, withinDays int) (int64, error) {
	return m.docExpiry, m.returnErr
}
func (m *mockRepository) GetProjectBudgetSummary(ctx context.Context, projectID uuid.UUID) (*ProjectBudgetSummary, error) {
	return m.budgetSummary, m.returnErr
}
func (m *mockRepository) GetInvoiceAging(ctx context.Context, projectID uuid.UUID) (*InvoiceAging, error) {
	return m.invoiceAging, m.returnErr
}
func (m *mockRepository) GetContractBalance(ctx context.Context, projectID uuid.UUID) (float64, error) {
	return m.contractBalance, m.returnErr
}
func (m *mockRepository) GetVOValue(ctx context.Context, projectID uuid.UUID) (float64, error) {
	return m.voValue, m.returnErr
}
func (m *mockRepository) GetRetentionBalance(ctx context.Context, projectID uuid.UUID) (float64, error) {
	return m.retention, m.returnErr
}
func (m *mockRepository) GetScheduleVariance(ctx context.Context, projectID uuid.UUID) (int, error) {
	return m.schedVariance, m.returnErr
}
func (m *mockRepository) GetProcurementValueByProject(ctx context.Context, f *ReportFilter) ([]ProjectValue, error) {
	return m.projValues, m.returnErr
}
func (m *mockRepository) GetProcurementValueByCategory(ctx context.Context, f *ReportFilter) ([]CategoryValue, error) {
	return m.catValues, m.returnErr
}
func (m *mockRepository) GetCostSavings(ctx context.Context, f *ReportFilter) (float64, error) {
	return m.costSavings, m.returnErr
}
func (m *mockRepository) GetDirectAppointmentRatio(ctx context.Context, f *ReportFilter) (float64, error) {
	return m.directRatio, m.returnErr
}
func (m *mockRepository) GetSingleBidderRatio(ctx context.Context, f *ReportFilter) (float64, error) {
	return m.singleRatio, m.returnErr
}

func (m *mockRepository) GetVendorConcentration(ctx context.Context, f *ReportFilter) ([]VendorConcentration, error) {
	return m.vendorConc, m.returnErr
}
func (m *mockRepository) GetTop10Vendors(ctx context.Context, f *ReportFilter) ([]TopVendor, error) {
	return m.top10, m.returnErr
}
func (m *mockRepository) GetProcurementCycleTime(ctx context.Context, f *ReportFilter) (float64, error) {
	return m.cycleTime, m.returnErr
}
func (m *mockRepository) GetFraudFlagCount(ctx context.Context, f *ReportFilter) (int64, error) {
	return m.fraudCount, m.returnErr
}

// --- Tests ---

func TestValidateFilter_NilFilter(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)
	err := svc.ValidateFilter(nil)
	if err != nil {
		t.Errorf("expected nil error for nil filter, got %v", err)
	}
}

func TestValidateFilter_ValidDateRange(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)
	from := time.Now().AddDate(0, -6, 0)
	to := time.Now()
	filter := &ReportFilter{DateFrom: &from, DateTo: &to}
	err := svc.ValidateFilter(filter)
	if err != nil {
		t.Errorf("expected nil error for valid 6-month range, got %v", err)
	}
}

func TestValidateFilter_ExceedsMaxDateRange(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)
	from := time.Now().AddDate(-3, 0, 0) // 36 months ago
	to := time.Now()
	filter := &ReportFilter{DateFrom: &from, DateTo: &to}
	err := svc.ValidateFilter(filter)
	if err == nil {
		t.Error("expected error for date range exceeding 24 months")
	}
}

func TestValidateFilter_DateToBeforeDateFrom(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)
	from := time.Now()
	to := time.Now().AddDate(0, -1, 0) // 1 month before from
	filter := &ReportFilter{DateFrom: &from, DateTo: &to}
	err := svc.ValidateFilter(filter)
	if err == nil {
		t.Error("expected error when date_to is before date_from")
	}
}

func TestGetOperationalDashboard_Success(t *testing.T) {
	repo := &mockRepository{
		prPending:      5,
		rfqActive:      3,
		rfqOverdue:     1,
		vendorRate:     75.5,
		poPending:      2,
		invoicePending: 4,
		docExpiry:      6,
	}
	svc := NewService(repo, nil)

	dashboard, err := svc.GetOperationalDashboard(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !dashboard.PRPending.Available {
		t.Error("expected PRPending to be available")
	}
	if dashboard.PRPending.Value != int64(5) {
		t.Errorf("expected PRPending=5, got %v", dashboard.PRPending.Value)
	}
	if !dashboard.VendorResponseRate.Available {
		t.Error("expected VendorResponseRate to be available")
	}
}

func TestGetProjectControlDashboard_BudgetCalculations(t *testing.T) {
	repo := &mockRepository{
		budgetSummary: &ProjectBudgetSummary{
			ApprovedBudget:    1000000,
			CommittedCost:     600000,
			ActualCost:        400000,
			ForecastFinalCost: 1100000,
			BudgetVariance:    400000,  // 1000000 - 600000
			CostOverrunRisk:   100000,  // 1100000 - 1000000
		},
		invoiceAging:    &InvoiceAging{Bracket0to30: 100000, Bracket31to60: 50000},
		contractBalance: 500000,
		voValue:         75000,
		retention:       50000,
		schedVariance:   -5,
	}
	svc := NewService(repo, nil)
	projectID := uuid.New()

	dashboard, err := svc.GetProjectControlDashboard(context.Background(), projectID, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Req 17.4: Budget variance = Approved Budget - Committed Cost
	if !dashboard.BudgetVariance.Available {
		t.Error("expected BudgetVariance to be available")
	}
	if dashboard.BudgetVariance.Value != float64(400000) {
		t.Errorf("expected BudgetVariance=400000, got %v", dashboard.BudgetVariance.Value)
	}

	// Req 17.5: Cost overrun risk = Forecast Final Cost - Approved Budget
	if !dashboard.CostOverrunRisk.Available {
		t.Error("expected CostOverrunRisk to be available")
	}
	if dashboard.CostOverrunRisk.Value != float64(100000) {
		t.Errorf("expected CostOverrunRisk=100000, got %v", dashboard.CostOverrunRisk.Value)
	}
}

func TestGetOperationalDashboard_DataUnavailable(t *testing.T) {
	repo := &mockRepository{
		returnErr: context.DeadlineExceeded,
	}
	svc := NewService(repo, nil)

	dashboard, err := svc.GetOperationalDashboard(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Req 17.10: "data unavailable" indicator for missing source data
	if dashboard.PRPending.Available {
		t.Error("expected PRPending to be unavailable when repo errors")
	}
	if dashboard.PRPending.Unavailable != "data unavailable" {
		t.Errorf("expected 'data unavailable' indicator, got %q", dashboard.PRPending.Unavailable)
	}
}

func TestExport_InvalidFormat(t *testing.T) {
	svc := NewService(&mockRepository{}, nil)
	req := &ExportRequest{
		ReportType: "operational",
		Format:     "csv", // unsupported
	}
	_, err := svc.Export(context.Background(), req)
	if err == nil {
		t.Error("expected error for unsupported format")
	}
}
