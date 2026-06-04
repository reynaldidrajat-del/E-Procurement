package fraud

import (
"context"
"encoding/json"
"testing"
"time"

"github.com/google/uuid"
)

// --- Mock Exception Repository ---

type mockExcRepo struct {
exceptions    []ExceptionReport
fewVendors    []ExcRFQFewVendorsRow
singleBids    []ExcRFQSingleBidRow
directNoJust  []ExcDirectNoJustRow
poAfterWork   []ExcPOAfterWorkRow
prAfterInv    []ExcPRAfterInvoiceRow
priceAbove    []ExcPriceAboveBenchRow
expiredDocs   []ExcExpiredDocsRow
invoiceNoGRN  []ExcInvoiceNoGRNRow
created       []ExceptionReport
}

func (m *mockExcRepo) ListExceptions(_ context.Context, f ListExceptionsFilter) ([]ExceptionReport, int64, error) {
var filtered []ExceptionReport
for _, e := range m.exceptions {
if f.ExceptionType != "" && e.ExceptionType != f.ExceptionType {
continue
}
if f.Severity != "" && e.Severity != f.Severity {
continue
}
if f.EntityType != "" && e.EntityType != f.EntityType {
continue
}
if f.Status != "" && e.Status != f.Status {
continue
}
filtered = append(filtered, e)
}
total := int64(len(filtered))
start := f.Offset
if start > len(filtered) {
start = len(filtered)
}
end := start + f.Limit
if end > len(filtered) {
end = len(filtered)
}
return filtered[start:end], total, nil
}

func (m *mockExcRepo) GetExceptionByID(_ context.Context, id uuid.UUID) (*ExceptionReport, error) {
for _, e := range m.exceptions {
if e.ID == id {
return &e, nil
}
}
return nil, ErrFlagNotFound
}

func (m *mockExcRepo) CreateException(_ context.Context, exc ExceptionReport) error {
m.created = append(m.created, exc)
return nil
}

func (m *mockExcRepo) ExceptionExists(_ context.Context, _ string, _ uuid.UUID) (bool, error) {
return false, nil
}

func (m *mockExcRepo) FindRFQsWithFewVendors(_ context.Context) ([]ExcRFQFewVendorsRow, error) {
return m.fewVendors, nil
}
func (m *mockExcRepo) FindRFQsWithSingleBid(_ context.Context) ([]ExcRFQSingleBidRow, error) {
return m.singleBids, nil
}
func (m *mockExcRepo) FindDirectAppointmentsNoJust(_ context.Context) ([]ExcDirectNoJustRow, error) {
return m.directNoJust, nil
}
func (m *mockExcRepo) FindPOsAfterWorkStart(_ context.Context) ([]ExcPOAfterWorkRow, error) {
return m.poAfterWork, nil
}
func (m *mockExcRepo) FindPRsAfterInvoice(_ context.Context) ([]ExcPRAfterInvoiceRow, error) {
return m.prAfterInv, nil
}
func (m *mockExcRepo) FindPricesAboveBenchmark(_ context.Context) ([]ExcPriceAboveBenchRow, error) {
return m.priceAbove, nil
}
func (m *mockExcRepo) FindExpiredDocsAtInvitation(_ context.Context) ([]ExcExpiredDocsRow, error) {
return m.expiredDocs, nil
}
func (m *mockExcRepo) FindInvoicesWithoutGRN(_ context.Context) ([]ExcInvoiceNoGRNRow, error) {
return m.invoiceNoGRN, nil
}

// --- Tests ---

func TestListExceptions_Pagination(t *testing.T) {
repo := &mockExcRepo{exceptions: makeExceptions(25)}
svc := NewExceptionService(repo)
result, err := svc.ListExceptions(context.Background(), ListExceptionsInput{Page: 1, PerPage: 10})
if err != nil {
t.Fatalf("unexpected error: %v", err)
}
if len(result.Exceptions) != 10 {
t.Errorf("expected 10, got %d", len(result.Exceptions))
}
if result.Total != 25 {
t.Errorf("expected total 25, got %d", result.Total)
}
}

func TestListExceptions_FilterByType(t *testing.T) {
repo := &mockExcRepo{exceptions: []ExceptionReport{
{ID: uuid.New(), ExceptionType: ExcTypeFewVendorsRFQ, Severity: SevMedium, EntityType: "rfq", Status: "open"},
{ID: uuid.New(), ExceptionType: ExcTypeSingleBid, Severity: SevHigh, EntityType: "rfq", Status: "open"},
{ID: uuid.New(), ExceptionType: ExcTypeFewVendorsRFQ, Severity: SevMedium, EntityType: "rfq", Status: "open"},
}}
svc := NewExceptionService(repo)
result, err := svc.ListExceptions(context.Background(), ListExceptionsInput{ExceptionType: ExcTypeFewVendorsRFQ})
if err != nil {
t.Fatalf("unexpected error: %v", err)
}
if result.Total != 2 {
t.Errorf("expected 2, got %d", result.Total)
}
}

func TestGenerateExceptions_AllTypes(t *testing.T) {
repo := &mockExcRepo{
fewVendors:   []ExcRFQFewVendorsRow{{RfqUUID: uuid.New(), RFQNumber: "RFQ-001", ProcurementRoute: "competitive_rfq", InvitedCount: 2, MinimumRequired: 3}},
singleBids:   []ExcRFQSingleBidRow{{RfqUUID: uuid.New(), RFQNumber: "RFQ-002", InvitedCount: 5}},
directNoJust: []ExcDirectNoJustRow{{RfqUUID: uuid.New(), RFQNumber: "RFQ-003"}},
poAfterWork:  []ExcPOAfterWorkRow{{PoUUID: uuid.New(), PONumber: "PO-001", POCreatedAt: time.Now(), WorkStartDate: time.Now().AddDate(0, -1, 0), DaysLate: 30}},
prAfterInv:   []ExcPRAfterInvoiceRow{{PrUUID: uuid.New(), PRNumber: "PR-001", PRCreatedAt: time.Now(), InvoiceNumber: "INV-001", InvoiceDate: time.Now().AddDate(0, -1, 0)}},
priceAbove:   []ExcPriceAboveBenchRow{{RfqUUID: uuid.New(), RFQNumber: "RFQ-004", WinningPrice: 120000, BenchmarkPrice: 100000, VariancePct: 20.0, VendorName: "Vendor A"}},
expiredDocs:  []ExcExpiredDocsRow{{VendorID: uuid.New(), VendorName: "Vendor B", RfqUUID: uuid.New(), RFQNumber: "RFQ-005", DocumentType: "NIB", ExpiryDate: time.Now().AddDate(0, -2, 0), InvitationDate: time.Now().AddDate(0, -1, 0)}},
invoiceNoGRN: []ExcInvoiceNoGRNRow{{InvoiceUUID: uuid.New(), InvoiceNumber: "INV-002", VendorName: "Vendor C", InvoiceValue: 50000, PONumber: "PO-002"}},
}
svc := NewExceptionService(repo)
count, err := svc.GenerateExceptions(context.Background())
if err != nil {
t.Fatalf("unexpected error: %v", err)
}
if count != 8 {
t.Errorf("expected 8 exceptions, got %d", count)
}
if len(repo.created) != 8 {
t.Errorf("expected 8 created, got %d", len(repo.created))
}
}

func TestGenerateExceptions_EvidenceFields(t *testing.T) {
repo := &mockExcRepo{
fewVendors: []ExcRFQFewVendorsRow{{RfqUUID: uuid.New(), RFQNumber: "RFQ-TEST", ProcurementRoute: "competitive_rfq", InvitedCount: 1, MinimumRequired: 3}},
}
svc := NewExceptionService(repo)
_, _ = svc.GenerateExceptions(context.Background())
if len(repo.created) != 1 {
t.Fatalf("expected 1, got %d", len(repo.created))
}
exc := repo.created[0]
if exc.ExceptionType == "" {
t.Error("exception_type must not be empty")
}
if exc.EntityReference == "" {
t.Error("entity_reference must not be empty")
}
if exc.Severity == "" {
t.Error("severity must not be empty")
}
if exc.DetectedAt.IsZero() {
t.Error("detected_at must not be zero")
}
if exc.Evidence == nil {
t.Error("evidence must not be nil")
}
var ev ExceptionEvidence
if err := json.Unmarshal(exc.Evidence, &ev); err != nil {
t.Errorf("evidence must be valid JSON: %v", err)
}
if ev.Details == nil {
t.Error("evidence.details must not be nil")
}
}

func TestGenerateExceptions_NoData(t *testing.T) {
repo := &mockExcRepo{}
svc := NewExceptionService(repo)
count, err := svc.GenerateExceptions(context.Background())
if err != nil {
t.Fatalf("unexpected error: %v", err)
}
if count != 0 {
t.Errorf("expected 0, got %d", count)
}
}

func makeExceptions(n int) []ExceptionReport {
out := make([]ExceptionReport, n)
for i := range out {
out[i] = ExceptionReport{ID: uuid.New(), ExceptionType: ExcTypeFewVendorsRFQ, EntityType: "rfq", EntityID: uuid.New(), Severity: SevMedium, Status: "open", DetectedAt: time.Now(), Evidence: json.RawMessage(`{"details":{}}`)}
}
return out
}
