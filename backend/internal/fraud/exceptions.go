package fraud

import (
"context"
"encoding/json"
"fmt"
"time"

"github.com/google/uuid"
"github.com/rs/zerolog/log"
)

// Exception type constants (Req 18.2)
const (
ExcTypeFewVendorsRFQ       = "rfq_fewer_vendors"
ExcTypeSingleBid           = "rfq_single_bid"
ExcTypeDirectNoJust        = "direct_no_justification"
ExcTypePOAfterWorkStart    = "po_after_work_start"
ExcTypePRAfterInvoice      = "pr_after_invoice"
ExcTypePriceAboveBenchmark = "price_above_benchmark"
ExcTypeExpiredVendorDocs   = "vendor_expired_documents"
ExcTypeInvoiceNoGRN        = "invoice_without_grn"
)

// Severity levels
const (
SevCritical = "critical"
SevHigh     = "high"
SevMedium   = "medium"
SevLow      = "low"
)

// ExceptionReport represents a generated exception item (Req 18.6).
type ExceptionReport struct {
ID              uuid.UUID       `json:"id"`
ExceptionType   string          `json:"exception_type"`
EntityType      string          `json:"entity_type"`
EntityID        uuid.UUID       `json:"entity_id"`
EntityReference string          `json:"entity_reference"`
Severity        string          `json:"severity"`
Description     string          `json:"description"`
Evidence        json.RawMessage `json:"evidence"`
DetectedAt      time.Time       `json:"detected_at"`
Status          string          `json:"status"`
}

// ExceptionEvidence holds supporting evidence data (Req 18.6).
type ExceptionEvidence struct {
Details     map[string]interface{} `json:"details"`
Threshold   interface{}            `json:"threshold,omitempty"`
ActualValue interface{}            `json:"actual_value,omitempty"`
}

// ListExceptionsInput holds filter parameters.
type ListExceptionsInput struct {
ExceptionType string
Severity      string
EntityType    string
Status        string
Page          int
PerPage       int
}

// ListExceptionsResult holds paginated results.
type ListExceptionsResult struct {
Exceptions []ExceptionReport `json:"exceptions"`
Total      int64             `json:"total"`
Page       int               `json:"page"`
PerPage    int               `json:"per_page"`
}

// ListExceptionsFilter for repository queries.
type ListExceptionsFilter struct {
ExceptionType string
Severity      string
EntityType    string
Status        string
Limit         int
Offset        int
}

// --- Exception Detection Row Types ---

type ExcRFQFewVendorsRow struct {
RfqUUID          uuid.UUID
RFQNumber        string
ProcurementRoute string
InvitedCount     int
MinimumRequired  int
}

type ExcRFQSingleBidRow struct {
RfqUUID      uuid.UUID
RFQNumber    string
InvitedCount int
}

type ExcDirectNoJustRow struct {
RfqUUID   uuid.UUID
RFQNumber string
}

type ExcPOAfterWorkRow struct {
PoUUID        uuid.UUID
PONumber      string
POCreatedAt   time.Time
WorkStartDate time.Time
DaysLate      int
}

type ExcPRAfterInvoiceRow struct {
PrUUID        uuid.UUID
PRNumber      string
PRCreatedAt   time.Time
InvoiceNumber string
InvoiceDate   time.Time
}

type ExcPriceAboveBenchRow struct {
RfqUUID        uuid.UUID
RFQNumber      string
WinningPrice   float64
BenchmarkPrice float64
VariancePct    float64
VendorName     string
}

type ExcExpiredDocsRow struct {
VendorID       uuid.UUID
VendorName     string
RfqUUID        uuid.UUID
RFQNumber      string
DocumentType   string
ExpiryDate     time.Time
InvitationDate time.Time
}

type ExcInvoiceNoGRNRow struct {
InvoiceUUID   uuid.UUID
InvoiceNumber string
VendorName    string
InvoiceValue  float64
PONumber      string
}

// ExceptionRepository defines data access for exception reports.
type ExceptionRepository interface {
ListExceptions(ctx context.Context, f ListExceptionsFilter) ([]ExceptionReport, int64, error)
GetExceptionByID(ctx context.Context, id uuid.UUID) (*ExceptionReport, error)
CreateException(ctx context.Context, exc ExceptionReport) error
ExceptionExists(ctx context.Context, excType string, entityID uuid.UUID) (bool, error)
FindRFQsWithFewVendors(ctx context.Context) ([]ExcRFQFewVendorsRow, error)
FindRFQsWithSingleBid(ctx context.Context) ([]ExcRFQSingleBidRow, error)
FindDirectAppointmentsNoJust(ctx context.Context) ([]ExcDirectNoJustRow, error)
FindPOsAfterWorkStart(ctx context.Context) ([]ExcPOAfterWorkRow, error)
FindPRsAfterInvoice(ctx context.Context) ([]ExcPRAfterInvoiceRow, error)
FindPricesAboveBenchmark(ctx context.Context) ([]ExcPriceAboveBenchRow, error)
FindExpiredDocsAtInvitation(ctx context.Context) ([]ExcExpiredDocsRow, error)
FindInvoicesWithoutGRN(ctx context.Context) ([]ExcInvoiceNoGRNRow, error)
}

// ExceptionService defines the exception reports service interface.
type ExceptionService interface {
ListExceptions(ctx context.Context, input ListExceptionsInput) (*ListExceptionsResult, error)
GetException(ctx context.Context, id uuid.UUID) (*ExceptionReport, error)
GenerateExceptions(ctx context.Context) (int, error)
}

type exceptionService struct {
repo ExceptionRepository
}

// NewExceptionService creates a new exception reports service.
func NewExceptionService(repo ExceptionRepository) ExceptionService {
return &exceptionService{repo: repo}
}

// ListExceptions returns paginated exception reports (Req 18.2, 18.6).
func (s *exceptionService) ListExceptions(ctx context.Context, input ListExceptionsInput) (*ListExceptionsResult, error) {
if input.Page <= 0 {
input.Page = 1
}
if input.PerPage <= 0 {
input.PerPage = 20
}
if input.PerPage > 100 {
input.PerPage = 100
}
offset := (input.Page - 1) * input.PerPage
exceptions, total, err := s.repo.ListExceptions(ctx, ListExceptionsFilter{
ExceptionType: input.ExceptionType, Severity: input.Severity,
EntityType: input.EntityType, Status: input.Status,
Limit: input.PerPage, Offset: offset,
})
if err != nil {
return nil, fmt.Errorf("listing exceptions: %w", err)
}
return &ListExceptionsResult{Exceptions: exceptions, Total: total, Page: input.Page, PerPage: input.PerPage}, nil
}

// GetException returns a single exception by ID.
func (s *exceptionService) GetException(ctx context.Context, id uuid.UUID) (*ExceptionReport, error) {
return s.repo.GetExceptionByID(ctx, id)
}

// GenerateExceptions runs all exception detection rules (Req 18.2).
func (s *exceptionService) GenerateExceptions(ctx context.Context) (int, error) {
var total int
type det struct {
name string
fn   func(context.Context) ([]ExceptionReport, error)
}
dets := []det{
{"few_vendors", s.detectFewVendors},
{"single_bid", s.detectSingleBid},
{"direct_no_just", s.detectDirectNoJust},
{"po_after_work", s.detectPOAfterWork},
{"pr_after_invoice", s.detectPRAfterInvoice},
{"price_above_bench", s.detectPriceAboveBench},
{"expired_docs", s.detectExpiredDocs},
{"invoice_no_grn", s.detectInvoiceNoGRN},
}
for _, d := range dets {
excs, err := d.fn(ctx)
if err != nil {
log.Error().Err(err).Str("detector", d.name).Msg("detection failed")
continue
}
for _, exc := range excs {
if err := s.repo.CreateException(ctx, exc); err != nil {
log.Error().Err(err).Str("detector", d.name).Msg("store failed")
continue
}
total++
}
}
log.Info().Int("total", total).Msg("exception generation completed")
return total, nil
}

func (s *exceptionService) detectFewVendors(ctx context.Context) ([]ExceptionReport, error) {
rows, err := s.repo.FindRFQsWithFewVendors(ctx)
if err != nil {
return nil, err
}
var out []ExceptionReport
for _, r := range rows {
ev, _ := json.Marshal(ExceptionEvidence{Details: map[string]interface{}{"rfq_number": r.RFQNumber, "route": r.ProcurementRoute, "invited": r.InvitedCount, "minimum": r.MinimumRequired}, Threshold: r.MinimumRequired, ActualValue: r.InvitedCount})
out = append(out, ExceptionReport{ID: uuid.New(), ExceptionType: ExcTypeFewVendorsRFQ, EntityType: "rfq", EntityID: r.RfqUUID, EntityReference: r.RFQNumber, Severity: SevMedium, Description: fmt.Sprintf("RFQ %s has %d vendors, below minimum %d", r.RFQNumber, r.InvitedCount, r.MinimumRequired), Evidence: ev, DetectedAt: time.Now(), Status: "open"})
}
return out, nil
}

func (s *exceptionService) detectSingleBid(ctx context.Context) ([]ExceptionReport, error) {
rows, err := s.repo.FindRFQsWithSingleBid(ctx)
if err != nil {
return nil, err
}
var out []ExceptionReport
for _, r := range rows {
ev, _ := json.Marshal(ExceptionEvidence{Details: map[string]interface{}{"rfq_number": r.RFQNumber, "bid_count": 1, "invited": r.InvitedCount}})
out = append(out, ExceptionReport{ID: uuid.New(), ExceptionType: ExcTypeSingleBid, EntityType: "rfq", EntityID: r.RfqUUID, EntityReference: r.RFQNumber, Severity: SevHigh, Description: fmt.Sprintf("RFQ %s received only 1 bid from %d invited", r.RFQNumber, r.InvitedCount), Evidence: ev, DetectedAt: time.Now(), Status: "open"})
}
return out, nil
}

func (s *exceptionService) detectDirectNoJust(ctx context.Context) ([]ExceptionReport, error) {
rows, err := s.repo.FindDirectAppointmentsNoJust(ctx)
if err != nil {
return nil, err
}
var out []ExceptionReport
for _, r := range rows {
ev, _ := json.Marshal(ExceptionEvidence{Details: map[string]interface{}{"rfq_number": r.RFQNumber, "route": "direct_appointment", "has_justification": false}})
out = append(out, ExceptionReport{ID: uuid.New(), ExceptionType: ExcTypeDirectNoJust, EntityType: "rfq", EntityID: r.RfqUUID, EntityReference: r.RFQNumber, Severity: SevCritical, Description: fmt.Sprintf("Direct appointment RFQ %s has no justification", r.RFQNumber), Evidence: ev, DetectedAt: time.Now(), Status: "open"})
}
return out, nil
}

func (s *exceptionService) detectPOAfterWork(ctx context.Context) ([]ExceptionReport, error) {
rows, err := s.repo.FindPOsAfterWorkStart(ctx)
if err != nil {
return nil, err
}
var out []ExceptionReport
for _, r := range rows {
ev, _ := json.Marshal(ExceptionEvidence{Details: map[string]interface{}{"po_number": r.PONumber, "po_created": r.POCreatedAt.Format(time.RFC3339), "work_start": r.WorkStartDate.Format("2006-01-02"), "days_late": r.DaysLate}, Threshold: r.WorkStartDate.Format("2006-01-02"), ActualValue: r.POCreatedAt.Format("2006-01-02")})
out = append(out, ExceptionReport{ID: uuid.New(), ExceptionType: ExcTypePOAfterWorkStart, EntityType: "purchase_order", EntityID: r.PoUUID, EntityReference: r.PONumber, Severity: SevHigh, Description: fmt.Sprintf("PO %s created %d days after work start", r.PONumber, r.DaysLate), Evidence: ev, DetectedAt: time.Now(), Status: "open"})
}
return out, nil
}

func (s *exceptionService) detectPRAfterInvoice(ctx context.Context) ([]ExceptionReport, error) {
rows, err := s.repo.FindPRsAfterInvoice(ctx)
if err != nil {
return nil, err
}
var out []ExceptionReport
for _, r := range rows {
ev, _ := json.Marshal(ExceptionEvidence{Details: map[string]interface{}{"pr_number": r.PRNumber, "pr_created": r.PRCreatedAt.Format(time.RFC3339), "invoice_number": r.InvoiceNumber, "invoice_date": r.InvoiceDate.Format("2006-01-02")}})
out = append(out, ExceptionReport{ID: uuid.New(), ExceptionType: ExcTypePRAfterInvoice, EntityType: "purchase_request", EntityID: r.PrUUID, EntityReference: r.PRNumber, Severity: SevCritical, Description: fmt.Sprintf("PR %s created after invoice %s received", r.PRNumber, r.InvoiceNumber), Evidence: ev, DetectedAt: time.Now(), Status: "open"})
}
return out, nil
}

func (s *exceptionService) detectPriceAboveBench(ctx context.Context) ([]ExceptionReport, error) {
rows, err := s.repo.FindPricesAboveBenchmark(ctx)
if err != nil {
return nil, err
}
var out []ExceptionReport
for _, r := range rows {
ev, _ := json.Marshal(ExceptionEvidence{Details: map[string]interface{}{"rfq_number": r.RFQNumber, "winning_price": r.WinningPrice, "benchmark": r.BenchmarkPrice, "variance_pct": r.VariancePct, "vendor": r.VendorName}, Threshold: 15.0, ActualValue: r.VariancePct})
out = append(out, ExceptionReport{ID: uuid.New(), ExceptionType: ExcTypePriceAboveBenchmark, EntityType: "rfq", EntityID: r.RfqUUID, EntityReference: r.RFQNumber, Severity: SevHigh, Description: fmt.Sprintf("RFQ %s winning price exceeds benchmark by %.1f%%", r.RFQNumber, r.VariancePct), Evidence: ev, DetectedAt: time.Now(), Status: "open"})
}
return out, nil
}

func (s *exceptionService) detectExpiredDocs(ctx context.Context) ([]ExceptionReport, error) {
rows, err := s.repo.FindExpiredDocsAtInvitation(ctx)
if err != nil {
return nil, err
}
var out []ExceptionReport
for _, r := range rows {
ev, _ := json.Marshal(ExceptionEvidence{Details: map[string]interface{}{"vendor_name": r.VendorName, "rfq_number": r.RFQNumber, "doc_type": r.DocumentType, "expiry": r.ExpiryDate.Format("2006-01-02"), "invitation": r.InvitationDate.Format("2006-01-02")}})
out = append(out, ExceptionReport{ID: uuid.New(), ExceptionType: ExcTypeExpiredVendorDocs, EntityType: "vendor", EntityID: r.VendorID, EntityReference: r.VendorName, Severity: SevMedium, Description: fmt.Sprintf("Vendor %s has expired %s at RFQ %s invitation", r.VendorName, r.DocumentType, r.RFQNumber), Evidence: ev, DetectedAt: time.Now(), Status: "open"})
}
return out, nil
}

func (s *exceptionService) detectInvoiceNoGRN(ctx context.Context) ([]ExceptionReport, error) {
rows, err := s.repo.FindInvoicesWithoutGRN(ctx)
if err != nil {
return nil, err
}
var out []ExceptionReport
for _, r := range rows {
ev, _ := json.Marshal(ExceptionEvidence{Details: map[string]interface{}{"invoice_number": r.InvoiceNumber, "vendor": r.VendorName, "value": r.InvoiceValue, "po_number": r.PONumber}})
out = append(out, ExceptionReport{ID: uuid.New(), ExceptionType: ExcTypeInvoiceNoGRN, EntityType: "invoice", EntityID: r.InvoiceUUID, EntityReference: r.InvoiceNumber, Severity: SevHigh, Description: fmt.Sprintf("Invoice %s submitted without matching GRN", r.InvoiceNumber), Evidence: ev, DetectedAt: time.Now(), Status: "open"})
}
return out, nil
}
