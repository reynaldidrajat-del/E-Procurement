package rfq

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// mockRepository implements Repository for testing.
type mockRepository struct {
	rfqs           map[uuid.UUID]db.Rfq
	rfqItems       map[uuid.UUID][]db.RfqItem
	rfqVendors     map[uuid.UUID][]db.RfqVendor
	vendors        map[uuid.UUID]db.Vendor
	projects       map[uuid.UUID]db.Project
	wbs            map[uuid.UUID]db.Wb
	costCodes      map[uuid.UUID]db.CostCode
	prs            map[uuid.UUID]db.PurchaseRequest
	prLineItems    map[uuid.UUID][]db.PrLineItem
	nextSeq        int64
	clarifications []Clarification
	addendums      []Addendum
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		rfqs:        make(map[uuid.UUID]db.Rfq),
		rfqItems:    make(map[uuid.UUID][]db.RfqItem),
		rfqVendors:  make(map[uuid.UUID][]db.RfqVendor),
		vendors:     make(map[uuid.UUID]db.Vendor),
		projects:    make(map[uuid.UUID]db.Project),
		wbs:         make(map[uuid.UUID]db.Wb),
		costCodes:   make(map[uuid.UUID]db.CostCode),
		prs:         make(map[uuid.UUID]db.PurchaseRequest),
		prLineItems: make(map[uuid.UUID][]db.PrLineItem),
		nextSeq:     1,
	}
}

func (m *mockRepository) CreateRFQ(ctx context.Context, arg db.CreateRFQParams) (db.Rfq, error) {
	id := uuid.New()
	rfq := db.Rfq{
		ID: id, RfqNumber: arg.RfqNumber, ProjectID: arg.ProjectID,
		WbsID: arg.WbsID, CostCodeID: arg.CostCodeID, PackageID: arg.PackageID,
		PrID: arg.PrID, Title: arg.Title, Level: arg.Level,
		ProcurementRoute: arg.ProcurementRoute, ScopeOfWork: arg.ScopeOfWork,
		SubmissionDeadline: arg.SubmissionDeadline, BidValidityDays: arg.BidValidityDays,
		PaymentTerms: arg.PaymentTerms, EvaluationMethod: arg.EvaluationMethod,
		TechnicalWeight: arg.TechnicalWeight, CommercialWeight: arg.CommercialWeight,
		ClarificationDeadline: arg.ClarificationDeadline, SealedBidding: arg.SealedBidding,
		BidOpeningTime: arg.BidOpeningTime, Status: arg.Status,
		DirectAppointmentJustification: arg.DirectAppointmentJustification,
		MinVendorsRequired:             arg.MinVendorsRequired, CreatedBy: arg.CreatedBy,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	m.rfqs[id] = rfq
	return rfq, nil
}

func (m *mockRepository) GetRFQByID(ctx context.Context, id uuid.UUID) (db.Rfq, error) {
	rfq, ok := m.rfqs[id]
	if !ok {
		return db.Rfq{}, pgx.ErrNoRows
	}
	return rfq, nil
}

func (m *mockRepository) ListRFQs(ctx context.Context, _ db.ListRFQsParams) ([]db.Rfq, error) {
	result := make([]db.Rfq, 0, len(m.rfqs))
	for _, rfq := range m.rfqs {
		result = append(result, rfq)
	}
	return result, nil
}

func (m *mockRepository) ListRFQsByProject(ctx context.Context, arg db.ListRFQsByProjectParams) ([]db.Rfq, error) {
	var result []db.Rfq
	for _, rfq := range m.rfqs {
		if rfq.ProjectID == arg.ProjectID {
			result = append(result, rfq)
		}
	}
	return result, nil
}

func (m *mockRepository) ListRFQsByStatus(ctx context.Context, arg db.ListRFQsByStatusParams) ([]db.Rfq, error) {
	var result []db.Rfq
	for _, rfq := range m.rfqs {
		if rfq.Status == arg.Status {
			result = append(result, rfq)
		}
	}
	return result, nil
}

func (m *mockRepository) UpdateRFQStatus(ctx context.Context, id uuid.UUID, status string) error {
	rfq, ok := m.rfqs[id]
	if !ok {
		return pgx.ErrNoRows
	}
	rfq.Status = status
	m.rfqs[id] = rfq
	return nil
}

func (m *mockRepository) GetNextRFQSequence(ctx context.Context, year string) (int64, error) {
	seq := m.nextSeq
	m.nextSeq++
	return seq, nil
}

func (m *mockRepository) CreateRFQItem(ctx context.Context, arg db.CreateRFQItemParams) (db.RfqItem, error) {
	item := db.RfqItem{
		ID: uuid.New(), RfqID: arg.RfqID, ItemCode: arg.ItemCode,
		Description: arg.Description, Quantity: arg.Quantity, Unit: arg.Unit,
		SortOrder: arg.SortOrder, CreatedAt: time.Now(),
	}
	m.rfqItems[arg.RfqID] = append(m.rfqItems[arg.RfqID], item)
	return item, nil
}

func (m *mockRepository) ListRFQItems(ctx context.Context, rfqID uuid.UUID) ([]db.RfqItem, error) {
	return m.rfqItems[rfqID], nil
}

func (m *mockRepository) InviteVendorToRFQ(ctx context.Context, arg db.InviteVendorToRFQParams) (db.RfqVendor, error) {
	// Check for duplicate
	for _, v := range m.rfqVendors[arg.RfqID] {
		if v.VendorID == arg.VendorID {
			return db.RfqVendor{}, errors.New("duplicate key value violates unique constraint")
		}
	}
	rv := db.RfqVendor{
		ID: uuid.New(), RfqID: arg.RfqID, VendorID: arg.VendorID,
		InvitedAt: time.Now(), Status: "invited",
	}
	m.rfqVendors[arg.RfqID] = append(m.rfqVendors[arg.RfqID], rv)
	return rv, nil
}

func (m *mockRepository) ListRFQVendors(ctx context.Context, rfqID uuid.UUID) ([]db.RfqVendor, error) {
	return m.rfqVendors[rfqID], nil
}

func (m *mockRepository) CountRFQVendors(ctx context.Context, rfqID uuid.UUID) (int64, error) {
	return int64(len(m.rfqVendors[rfqID])), nil
}

func (m *mockRepository) GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error) {
	v, ok := m.vendors[id]
	if !ok {
		return db.Vendor{}, pgx.ErrNoRows
	}
	return v, nil
}

func (m *mockRepository) GetPurchaseRequestByID(ctx context.Context, id uuid.UUID) (db.PurchaseRequest, error) {
	pr, ok := m.prs[id]
	if !ok {
		return db.PurchaseRequest{}, pgx.ErrNoRows
	}
	return pr, nil
}

func (m *mockRepository) ListPRLineItems(ctx context.Context, prID uuid.UUID) ([]db.PrLineItem, error) {
	return m.prLineItems[prID], nil
}

func (m *mockRepository) GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error) {
	p, ok := m.projects[id]
	if !ok {
		return db.Project{}, pgx.ErrNoRows
	}
	return p, nil
}

func (m *mockRepository) GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error) {
	w, ok := m.wbs[id]
	if !ok {
		return db.Wb{}, pgx.ErrNoRows
	}
	return w, nil
}

func (m *mockRepository) GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error) {
	c, ok := m.costCodes[id]
	if !ok {
		return db.CostCode{}, pgx.ErrNoRows
	}
	return c, nil
}

func (m *mockRepository) CreateClarification(ctx context.Context, rfqID, vendorID uuid.UUID, question string) (Clarification, error) {
	c := Clarification{ID: uuid.New(), RfqID: rfqID, VendorID: vendorID, Question: question, Visibility: "private", CreatedAt: time.Now()}
	m.clarifications = append(m.clarifications, c)
	return c, nil
}

func (m *mockRepository) AnswerClarification(ctx context.Context, id uuid.UUID, answer string, visibility string, answeredBy uuid.UUID) (Clarification, error) {
	for i, c := range m.clarifications {
		if c.ID == id {
			m.clarifications[i].Answer = &answer
			m.clarifications[i].Visibility = visibility
			m.clarifications[i].AnsweredBy = &answeredBy
			now := time.Now()
			m.clarifications[i].AnsweredAt = &now
			return m.clarifications[i], nil
		}
	}
	return Clarification{}, pgx.ErrNoRows
}

func (m *mockRepository) ListClarifications(ctx context.Context, rfqID uuid.UUID) ([]Clarification, error) {
	var result []Clarification
	for _, c := range m.clarifications {
		if c.RfqID == rfqID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *mockRepository) CreateAddendum(ctx context.Context, rfqID uuid.UUID, title, content string, extendDeadline *time.Time, issuedBy uuid.UUID) (Addendum, error) {
	a := Addendum{ID: uuid.New(), RfqID: rfqID, Title: title, Content: content, ExtendDeadline: extendDeadline, IssuedBy: issuedBy, CreatedAt: time.Now()}
	m.addendums = append(m.addendums, a)
	return a, nil
}

func (m *mockRepository) ListAddendums(ctx context.Context, rfqID uuid.UUID) ([]Addendum, error) {
	var result []Addendum
	for _, a := range m.addendums {
		if a.RfqID == rfqID {
			result = append(result, a)
		}
	}
	return result, nil
}

func (m *mockRepository) CreateRouteOverride(ctx context.Context, rfqID uuid.UUID, originalRoute, newRoute, justification string, requestedBy uuid.UUID) (RouteOverride, error) {
	return RouteOverride{ID: uuid.New(), RfqID: rfqID, OriginalRoute: originalRoute, NewRoute: newRoute, Justification: justification, Status: "pending", RequestedBy: requestedBy, CreatedAt: time.Now()}, nil
}

func (m *mockRepository) ApproveRouteOverride(ctx context.Context, id uuid.UUID, approvedBy uuid.UUID) error {
	return nil
}

func (m *mockRepository) GetPendingRouteOverride(ctx context.Context, rfqID uuid.UUID) (*RouteOverride, error) {
	return nil, pgx.ErrNoRows
}

func (m *mockRepository) CreateFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID, justification string, requestedBy uuid.UUID) (FewerVendorsOverride, error) {
	return FewerVendorsOverride{ID: uuid.New(), RfqID: rfqID, Justification: justification, Status: "pending", RequestedBy: requestedBy, CreatedAt: time.Now()}, nil
}

func (m *mockRepository) ApproveFewerVendorsOverride(ctx context.Context, id uuid.UUID, approvedBy uuid.UUID) error {
	return nil
}

func (m *mockRepository) GetPendingFewerVendorsOverride(ctx context.Context, rfqID uuid.UUID) (*FewerVendorsOverride, error) {
	return nil, pgx.ErrNoRows
}

// --- Test Helper ---

func setupTestService() (Service, *mockRepository) {
	repo := newMockRepo()
	svc := NewService(repo)

	// Setup test data
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	repo.projects[projectID] = db.Project{ID: projectID, Status: "active", ProjectCode: "PRJ-001"}
	repo.wbs[wbsID] = db.Wb{ID: wbsID, ProjectID: projectID, Code: "WBS-01"}
	repo.costCodes[costCodeID] = db.CostCode{ID: costCodeID, ProjectID: projectID, Code: "CC-01"}

	return svc, repo
}

// --- Tests ---

func TestCreateRFQ_Success(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	userID := uuid.New()

	// Get project/wbs/costcode IDs from repo
	var projectID, wbsID, costCodeID uuid.UUID
	for id := range repo.projects {
		projectID = id
	}
	for id := range repo.wbs {
		wbsID = id
	}
	for id := range repo.costCodes {
		costCodeID = id
	}

	input := CreateRFQInput{
		ProjectID:          projectID.String(),
		WbsID:              wbsID.String(),
		CostCodeID:         costCodeID.String(),
		Title:              "Test RFQ",
		Level:              1,
		ProcurementRoute:   "simple_rfq",
		ScopeOfWork:        "Supply of materials",
		SubmissionDeadline: time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
		BidValidityDays:    30,
		EvaluationMethod:   "weighted_scoring",
		TechnicalWeight:    60,
		CommercialWeight:   40,
	}

	rfq, err := svc.CreateRFQ(ctx, userID, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rfq == nil {
		t.Fatal("expected RFQ response, got nil")
	}
	if rfq.Status != "draft" {
		t.Errorf("expected status draft, got %s", rfq.Status)
	}
	if rfq.MinVendorsRequired != 2 {
		t.Errorf("expected min vendors 2 for simple_rfq, got %d", rfq.MinVendorsRequired)
	}
	if rfq.TechnicalWeight != 60 || rfq.CommercialWeight != 40 {
		t.Errorf("expected weights 60/40, got %d/%d", rfq.TechnicalWeight, rfq.CommercialWeight)
	}
}

func TestCreateRFQ_WeightsInvalid(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	userID := uuid.New()

	var projectID, wbsID, costCodeID uuid.UUID
	for id := range repo.projects {
		projectID = id
	}
	for id := range repo.wbs {
		wbsID = id
	}
	for id := range repo.costCodes {
		costCodeID = id
	}

	input := CreateRFQInput{
		ProjectID:          projectID.String(),
		WbsID:              wbsID.String(),
		CostCodeID:         costCodeID.String(),
		Title:              "Test RFQ",
		ProcurementRoute:   "simple_rfq",
		ScopeOfWork:        "Supply of materials",
		SubmissionDeadline: time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
		BidValidityDays:    30,
		EvaluationMethod:   "weighted_scoring",
		TechnicalWeight:    60,
		CommercialWeight:   50, // Sum = 110, invalid
	}

	_, err := svc.CreateRFQ(ctx, userID, input)
	if !errors.Is(err, ErrWeightsInvalid) {
		t.Fatalf("expected ErrWeightsInvalid, got %v", err)
	}
}

func TestCreateRFQ_DirectAppointmentNoJustification(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	userID := uuid.New()

	var projectID, wbsID, costCodeID uuid.UUID
	for id := range repo.projects {
		projectID = id
	}
	for id := range repo.wbs {
		wbsID = id
	}
	for id := range repo.costCodes {
		costCodeID = id
	}

	input := CreateRFQInput{
		ProjectID:                      projectID.String(),
		WbsID:                          wbsID.String(),
		CostCodeID:                     costCodeID.String(),
		Title:                          "Direct Appointment RFQ",
		ProcurementRoute:               "direct_appointment",
		ScopeOfWork:                    "Emergency supply",
		SubmissionDeadline:             time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
		BidValidityDays:                30,
		EvaluationMethod:               "weighted_scoring",
		TechnicalWeight:                70,
		CommercialWeight:               30,
		DirectAppointmentJustification: "short", // Less than 50 chars
	}

	_, err := svc.CreateRFQ(ctx, userID, input)
	if !errors.Is(err, ErrDirectAppointmentNoJust) {
		t.Fatalf("expected ErrDirectAppointmentNoJust, got %v", err)
	}
}

func TestInviteVendor_Success(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	userID := uuid.New()

	var projectID, wbsID, costCodeID uuid.UUID
	for id := range repo.projects {
		projectID = id
	}
	for id := range repo.wbs {
		wbsID = id
	}
	for id := range repo.costCodes {
		costCodeID = id
	}

	// Create RFQ first
	input := CreateRFQInput{
		ProjectID: projectID.String(), WbsID: wbsID.String(), CostCodeID: costCodeID.String(),
		Title: "Test RFQ", ProcurementRoute: "simple_rfq", ScopeOfWork: "Test",
		SubmissionDeadline: time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
		BidValidityDays:    30, EvaluationMethod: "weighted_scoring",
		TechnicalWeight: 50, CommercialWeight: 50,
	}
	rfq, _ := svc.CreateRFQ(ctx, userID, input)

	// Add a vendor
	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{ID: vendorID, Status: "registered", VendorName: "Test Vendor"}

	rv, err := svc.InviteVendor(ctx, rfq.ID, InviteVendorInput{VendorID: vendorID.String()})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rv.VendorID != vendorID {
		t.Errorf("expected vendor ID %s, got %s", vendorID, rv.VendorID)
	}
	if rv.Status != "invited" {
		t.Errorf("expected status invited, got %s", rv.Status)
	}
}

func TestInviteVendor_ExcludeSuspended(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	userID := uuid.New()

	var projectID, wbsID, costCodeID uuid.UUID
	for id := range repo.projects {
		projectID = id
	}
	for id := range repo.wbs {
		wbsID = id
	}
	for id := range repo.costCodes {
		costCodeID = id
	}

	input := CreateRFQInput{
		ProjectID: projectID.String(), WbsID: wbsID.String(), CostCodeID: costCodeID.String(),
		Title: "Test RFQ", ProcurementRoute: "simple_rfq", ScopeOfWork: "Test",
		SubmissionDeadline: time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
		BidValidityDays:    30, EvaluationMethod: "weighted_scoring",
		TechnicalWeight: 50, CommercialWeight: 50,
	}
	rfq, _ := svc.CreateRFQ(ctx, userID, input)

	// Add a suspended vendor
	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{ID: vendorID, Status: "suspended", VendorName: "Bad Vendor"}

	_, err := svc.InviteVendor(ctx, rfq.ID, InviteVendorInput{VendorID: vendorID.String()})
	if !errors.Is(err, ErrVendorExcluded) {
		t.Fatalf("expected ErrVendorExcluded, got %v", err)
	}
}

func TestPublishRFQ_MinVendorsNotMet(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	userID := uuid.New()

	var projectID, wbsID, costCodeID uuid.UUID
	for id := range repo.projects {
		projectID = id
	}
	for id := range repo.wbs {
		wbsID = id
	}
	for id := range repo.costCodes {
		costCodeID = id
	}

	input := CreateRFQInput{
		ProjectID: projectID.String(), WbsID: wbsID.String(), CostCodeID: costCodeID.String(),
		Title: "Test RFQ", ProcurementRoute: "competitive_rfq", ScopeOfWork: "Test",
		SubmissionDeadline: time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
		BidValidityDays:    30, EvaluationMethod: "weighted_scoring",
		TechnicalWeight: 50, CommercialWeight: 50,
	}
	rfq, _ := svc.CreateRFQ(ctx, userID, input)

	// Only invite 1 vendor (need 3 for competitive)
	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{ID: vendorID, Status: "registered"}
	_, _ = svc.InviteVendor(ctx, rfq.ID, InviteVendorInput{VendorID: vendorID.String()})

	_, err := svc.PublishRFQ(ctx, rfq.ID)
	if !errors.Is(err, ErrMinVendorsNotMet) {
		t.Fatalf("expected ErrMinVendorsNotMet, got %v", err)
	}
}

func TestPublishRFQ_Success(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	userID := uuid.New()

	var projectID, wbsID, costCodeID uuid.UUID
	for id := range repo.projects {
		projectID = id
	}
	for id := range repo.wbs {
		wbsID = id
	}
	for id := range repo.costCodes {
		costCodeID = id
	}

	input := CreateRFQInput{
		ProjectID: projectID.String(), WbsID: wbsID.String(), CostCodeID: costCodeID.String(),
		Title: "Test RFQ", ProcurementRoute: "simple_rfq", ScopeOfWork: "Test",
		SubmissionDeadline: time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
		BidValidityDays:    30, EvaluationMethod: "weighted_scoring",
		TechnicalWeight: 50, CommercialWeight: 50,
	}
	rfq, _ := svc.CreateRFQ(ctx, userID, input)

	// Invite 2 vendors (min for simple_rfq)
	for i := 0; i < 2; i++ {
		vID := uuid.New()
		repo.vendors[vID] = db.Vendor{ID: vID, Status: "registered"}
		_, _ = svc.InviteVendor(ctx, rfq.ID, InviteVendorInput{VendorID: vID.String()})
	}

	published, err := svc.PublishRFQ(ctx, rfq.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if published.Status != "published" {
		t.Errorf("expected status published, got %s", published.Status)
	}
}

func TestSubmitClarification_DeadlinePassed(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	userID := uuid.New()

	var projectID, wbsID, costCodeID uuid.UUID
	for id := range repo.projects {
		projectID = id
	}
	for id := range repo.wbs {
		wbsID = id
	}
	for id := range repo.costCodes {
		costCodeID = id
	}

	// Create RFQ with past clarification deadline
	pastDeadline := time.Now().Add(-24 * time.Hour).Format(time.RFC3339)
	input := CreateRFQInput{
		ProjectID: projectID.String(), WbsID: wbsID.String(), CostCodeID: costCodeID.String(),
		Title: "Test RFQ", ProcurementRoute: "simple_rfq", ScopeOfWork: "Test",
		SubmissionDeadline:    time.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
		ClarificationDeadline: pastDeadline,
		BidValidityDays:       30, EvaluationMethod: "weighted_scoring",
		TechnicalWeight: 50, CommercialWeight: 50,
	}
	rfq, _ := svc.CreateRFQ(ctx, userID, input)

	vendorID := uuid.New()
	_, err := svc.SubmitClarification(ctx, rfq.ID, ClarificationInput{
		VendorID: vendorID.String(),
		Question: "What is the delivery schedule?",
	})
	if !errors.Is(err, ErrClarificationDeadline) {
		t.Fatalf("expected ErrClarificationDeadline, got %v", err)
	}
}

func TestMinVendorsForRoute(t *testing.T) {
	tests := []struct {
		route    string
		expected int
	}{
		{"simple_rfq", 2},
		{"competitive_rfq", 3},
		{"technical_commercial_rfq", 3},
		{"formal_tender", 3},
		{"two_envelope_tender", 3},
		{"direct_appointment", 1},
		{"emergency_purchase", 1},
	}

	for _, tt := range tests {
		t.Run(tt.route, func(t *testing.T) {
			got := minVendorsForRoute(tt.route)
			if got != tt.expected {
				t.Errorf("minVendorsForRoute(%s) = %d, want %d", tt.route, got, tt.expected)
			}
		})
	}
}

func TestDetermineRoute(t *testing.T) {
	tests := []struct {
		value    float64
		risk     string
		expected string
	}{
		{50000000, "low", "simple_rfq"},
		{200000000, "low", "competitive_rfq"},
		{200000000, "medium", "competitive_rfq"},
		{2000000000, "low", "formal_tender"},
		{50000000, "high", "formal_tender"},
	}

	for _, tt := range tests {
		got := DetermineRoute(tt.value, tt.risk)
		if got != tt.expected {
			t.Errorf("DetermineRoute(%f, %s) = %s, want %s", tt.value, tt.risk, got, tt.expected)
		}
	}
}

// Ensure unused imports are consumed
var _ = pgtype.UUID{}
