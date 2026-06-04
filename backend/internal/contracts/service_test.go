package contracts

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock Repository ---

type mockRepository struct {
	contracts       map[uuid.UUID]db.Contract
	milestones      map[uuid.UUID][]db.ContractMilestone
	variationOrders map[uuid.UUID][]db.VariationOrder
	auditEntries    map[uuid.UUID][]AuditEntry
	contractSeq     int64
	voSeq           map[uuid.UUID]int64
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		contracts:       make(map[uuid.UUID]db.Contract),
		milestones:      make(map[uuid.UUID][]db.ContractMilestone),
		variationOrders: make(map[uuid.UUID][]db.VariationOrder),
		auditEntries:    make(map[uuid.UUID][]AuditEntry),
		voSeq:           make(map[uuid.UUID]int64),
	}
}

func (m *mockRepository) CreateContract(_ context.Context, arg db.CreateContractParams) (db.Contract, error) {
	id := uuid.New()
	c := db.Contract{
		ID:                           id,
		ContractNumber:               arg.ContractNumber,
		Title:                        arg.Title,
		VendorID:                     arg.VendorID,
		ProjectID:                    arg.ProjectID,
		Scope:                        arg.Scope,
		OriginalValue:                arg.OriginalValue,
		CurrentValue:                 arg.CurrentValue,
		ContractType:                 arg.ContractType,
		StartDate:                    arg.StartDate,
		EndDate:                      arg.EndDate,
		PaymentTerms:                 arg.PaymentTerms,
		RetentionPercentage:          arg.RetentionPercentage,
		LiquidatedDamagesRate:        arg.LiquidatedDamagesRate,
		DefectLiabilityDays:          arg.DefectLiabilityDays,
		InsuranceRequirements:        arg.InsuranceRequirements,
		PerformanceBondPercentage:    arg.PerformanceBondPercentage,
		AdvancePaymentBondPercentage: arg.AdvancePaymentBondPercentage,
		ChangeOrderRules:             arg.ChangeOrderRules,
		TerminationClause:            arg.TerminationClause,
		Status:                       arg.Status,
		CreatedBy:                    arg.CreatedBy,
		CreatedAt:                    time.Now(),
		UpdatedAt:                    time.Now(),
	}
	m.contracts[id] = c
	return c, nil
}

func (m *mockRepository) GetContractByID(_ context.Context, id uuid.UUID) (db.Contract, error) {
	c, ok := m.contracts[id]
	if !ok {
		return db.Contract{}, pgx.ErrNoRows
	}
	return c, nil
}

func (m *mockRepository) GetContractByNumber(_ context.Context, num string) (db.Contract, error) {
	for _, c := range m.contracts {
		if c.ContractNumber == num {
			return c, nil
		}
	}
	return db.Contract{}, pgx.ErrNoRows
}

func (m *mockRepository) UpdateContractStatus(_ context.Context, arg db.UpdateContractStatusParams) error {
	c, ok := m.contracts[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	c.Status = arg.Status
	m.contracts[arg.ID] = c
	return nil
}

func (m *mockRepository) UpdateContractValue(_ context.Context, arg db.UpdateContractValueParams) error {
	c, ok := m.contracts[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	c.CurrentValue = arg.CurrentValue
	m.contracts[arg.ID] = c
	return nil
}

func (m *mockRepository) UpdateContractEndDate(_ context.Context, arg db.UpdateContractEndDateParams) error {
	c, ok := m.contracts[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	c.RevisedEndDate = arg.RevisedEndDate
	m.contracts[arg.ID] = c
	return nil
}

func (m *mockRepository) ListContracts(_ context.Context, limit, offset int32) ([]db.Contract, error) {
	var result []db.Contract
	for _, c := range m.contracts {
		result = append(result, c)
	}
	return result, nil
}

func (m *mockRepository) ListContractsByProject(_ context.Context, projectID uuid.UUID, limit, offset int32) ([]db.Contract, error) {
	var result []db.Contract
	for _, c := range m.contracts {
		if c.ProjectID == projectID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *mockRepository) ListContractsByVendor(_ context.Context, vendorID uuid.UUID, limit, offset int32) ([]db.Contract, error) {
	var result []db.Contract
	for _, c := range m.contracts {
		if c.VendorID == vendorID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *mockRepository) CountContracts(_ context.Context) (int64, error) {
	return int64(len(m.contracts)), nil
}

func (m *mockRepository) GetNextContractSequence(_ context.Context, year string) (int64, error) {
	m.contractSeq++
	return m.contractSeq, nil
}

// Milestone mocks
func (m *mockRepository) CreateContractMilestone(_ context.Context, arg db.CreateContractMilestoneParams) (db.ContractMilestone, error) {
	ms := db.ContractMilestone{
		ID:          uuid.New(),
		ContractID:  arg.ContractID,
		Description: arg.Description,
		DueDate:     arg.DueDate,
		Deliverable: arg.Deliverable,
		Status:      arg.Status,
		CreatedAt:   time.Now(),
	}
	m.milestones[arg.ContractID] = append(m.milestones[arg.ContractID], ms)
	return ms, nil
}

func (m *mockRepository) ListContractMilestones(_ context.Context, contractID uuid.UUID) ([]db.ContractMilestone, error) {
	return m.milestones[contractID], nil
}

func (m *mockRepository) GetContractMilestoneByID(_ context.Context, id uuid.UUID) (db.ContractMilestone, error) {
	for _, msList := range m.milestones {
		for _, ms := range msList {
			if ms.ID == id {
				return ms, nil
			}
		}
	}
	return db.ContractMilestone{}, pgx.ErrNoRows
}

func (m *mockRepository) UpdateMilestoneStatus(_ context.Context, arg db.UpdateMilestoneStatusParams) error {
	return nil
}

func (m *mockRepository) ListMilestonesDueSoon(_ context.Context, withinDays int) ([]db.ContractMilestone, error) {
	var result []db.ContractMilestone
	now := time.Now()
	deadline := now.AddDate(0, 0, withinDays)
	for _, msList := range m.milestones {
		for _, ms := range msList {
			if ms.DueDate.Valid && ms.Status != "completed" {
				if ms.DueDate.Time.After(now) && ms.DueDate.Time.Before(deadline) {
					result = append(result, ms)
				}
			}
		}
	}
	return result, nil
}

// Variation Order mocks
func (m *mockRepository) CreateVariationOrder(_ context.Context, arg db.CreateVariationOrderParams) (db.VariationOrder, error) {
	vo := db.VariationOrder{
		ID:                 uuid.New(),
		VoNumber:           arg.VoNumber,
		ContractID:         arg.ContractID,
		Reason:             arg.Reason,
		ScopeChange:        arg.ScopeChange,
		QuantityChange:     arg.QuantityChange,
		PriceChange:        arg.PriceChange,
		ScheduleImpactDays: arg.ScheduleImpactDays,
		Status:             arg.Status,
		CreatedBy:          arg.CreatedBy,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
	m.variationOrders[arg.ContractID] = append(m.variationOrders[arg.ContractID], vo)
	return vo, nil
}

func (m *mockRepository) GetVariationOrderByID(_ context.Context, id uuid.UUID) (db.VariationOrder, error) {
	for _, voList := range m.variationOrders {
		for _, vo := range voList {
			if vo.ID == id {
				return vo, nil
			}
		}
	}
	return db.VariationOrder{}, pgx.ErrNoRows
}

func (m *mockRepository) ListVariationOrdersByContract(_ context.Context, contractID uuid.UUID) ([]db.VariationOrder, error) {
	return m.variationOrders[contractID], nil
}

func (m *mockRepository) UpdateVariationOrderStatus(_ context.Context, arg db.UpdateVariationOrderStatusParams) error {
	for cID, voList := range m.variationOrders {
		for i, vo := range voList {
			if vo.ID == arg.ID {
				m.variationOrders[cID][i].Status = arg.Status
				return nil
			}
		}
	}
	return pgx.ErrNoRows
}

func (m *mockRepository) RejectVariationOrder(_ context.Context, arg db.RejectVariationOrderParams) error {
	for cID, voList := range m.variationOrders {
		for i, vo := range voList {
			if vo.ID == arg.ID {
				m.variationOrders[cID][i].Status = VOStatusRejected
				m.variationOrders[cID][i].RejectionReason = arg.RejectionReason
				return nil
			}
		}
	}
	return pgx.ErrNoRows
}

func (m *mockRepository) SumApprovedVOPriceChanges(_ context.Context, contractID uuid.UUID) (pgtype.Numeric, error) {
	var total float64
	for _, vo := range m.variationOrders[contractID] {
		if vo.Status == VOStatusApproved {
			total += numericToFloat64(vo.PriceChange)
		}
	}
	return float64ToNumeric(total), nil
}

func (m *mockRepository) GetNextVOSequence(_ context.Context, contractID uuid.UUID) (int64, error) {
	m.voSeq[contractID]++
	return m.voSeq[contractID], nil
}

// Audit trail mocks
func (m *mockRepository) ListContractAuditTrail(_ context.Context, contractID uuid.UUID, limit, offset int32) ([]AuditEntry, error) {
	return m.auditEntries[contractID], nil
}

func (m *mockRepository) CreateAuditEntry(_ context.Context, entry AuditEntry) error {
	m.auditEntries[entry.ContractID] = append(m.auditEntries[entry.ContractID], entry)
	return nil
}

// --- Helper ---

func makeNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

func createTestContract(t *testing.T, svc Service, userID uuid.UUID) *ContractResponse {
	t.Helper()
	input := CreateContractInput{
		Title:         "Test Contract",
		VendorID:      uuid.New().String(),
		ProjectID:     uuid.New().String(),
		Scope:         "Full construction scope",
		OriginalValue: 1000000.00,
		ContractType:  "lump_sum",
		StartDate:     "2025-01-01",
		EndDate:       "2025-12-31",
		PaymentTerms:  "Net 30",
		Milestones: []MilestoneInput{
			{Description: "Foundation complete", DueDate: "2025-03-01"},
			{Description: "Structure complete", DueDate: "2025-06-01"},
		},
	}
	contract, err := svc.CreateContract(context.Background(), userID, input)
	if err != nil {
		t.Fatalf("failed to create test contract: %v", err)
	}
	return contract
}

// --- Tests ---

func TestCreateContract_Success(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	contract := createTestContract(t, svc, userID)

	if contract.ContractNumber == "" {
		t.Error("expected contract number to be generated")
	}
	if contract.Status != ContractStatusPendingLegal {
		t.Errorf("expected status pending_legal, got %s", contract.Status)
	}
	if contract.OriginalValue != 1000000.00 {
		t.Errorf("expected original value 1000000, got %.2f", contract.OriginalValue)
	}
	if contract.CurrentValue != 1000000.00 {
		t.Errorf("expected current value = original value, got %.2f", contract.CurrentValue)
	}
	if len(contract.Milestones) != 2 {
		t.Errorf("expected 2 milestones, got %d", len(contract.Milestones))
	}
}

func TestCreateContract_AutoNumberFormat(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	contract := createTestContract(t, svc, userID)

	year := fmt.Sprintf("%d", time.Now().Year())
	expected := fmt.Sprintf("CTR-%s-0001", year)
	if contract.ContractNumber != expected {
		t.Errorf("expected %s, got %s", expected, contract.ContractNumber)
	}
}

func TestCreateContract_InvalidInput(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	input := CreateContractInput{
		Title:         "Test",
		VendorID:      "invalid-uuid",
		ProjectID:     uuid.New().String(),
		Scope:         "Scope",
		OriginalValue: 100,
		ContractType:  "lump_sum",
		StartDate:     "2025-01-01",
		EndDate:       "2025-12-31",
	}
	_, err := svc.CreateContract(context.Background(), userID, input)
	if err == nil {
		t.Error("expected error for invalid vendor_id")
	}
}

func TestCreateVariationOrder_Success(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	contract := createTestContract(t, svc, userID)

	voInput := CreateVOInput{
		Reason:             "Additional foundation work",
		ScopeChange:        "Extended piling depth",
		PriceChange:        50000.00,
		ScheduleImpactDays: int32Ptr(14),
	}

	vo, err := svc.CreateVariationOrder(context.Background(), userID, contract.ID, voInput)
	if err != nil {
		t.Fatalf("failed to create VO: %v", err)
	}

	if vo.Status != VOStatusSubmitted {
		t.Errorf("expected status submitted, got %s", vo.Status)
	}
	if vo.PriceChange != 50000.00 {
		t.Errorf("expected price change 50000, got %.2f", vo.PriceChange)
	}
	if vo.VONumber == "" {
		t.Error("expected VO number to be generated")
	}
}

func TestApproveVO_UpdatesContractValue(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	contract := createTestContract(t, svc, userID)

	voInput := CreateVOInput{
		Reason:      "Extra work",
		ScopeChange: "Additional scope",
		PriceChange: 100000.00,
	}
	vo, err := svc.CreateVariationOrder(context.Background(), userID, contract.ID, voInput)
	if err != nil {
		t.Fatalf("failed to create VO: %v", err)
	}

	// Approve the VO
	approvedVO, err := svc.ApproveVO(context.Background(), userID, vo.ID)
	if err != nil {
		t.Fatalf("failed to approve VO: %v", err)
	}

	if approvedVO.Status != VOStatusApproved {
		t.Errorf("expected status approved, got %s", approvedVO.Status)
	}

	// Verify contract value updated
	updatedContract, err := svc.GetContract(context.Background(), contract.ID)
	if err != nil {
		t.Fatalf("failed to get contract: %v", err)
	}

	expectedValue := 1000000.00 + 100000.00
	if updatedContract.CurrentValue != expectedValue {
		t.Errorf("expected current value %.2f, got %.2f", expectedValue, updatedContract.CurrentValue)
	}
}

func TestRejectVO_ContractValueUnchanged(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	contract := createTestContract(t, svc, userID)

	voInput := CreateVOInput{
		Reason:      "Extra work",
		ScopeChange: "Additional scope",
		PriceChange: 200000.00,
	}
	vo, err := svc.CreateVariationOrder(context.Background(), userID, contract.ID, voInput)
	if err != nil {
		t.Fatalf("failed to create VO: %v", err)
	}

	// Reject the VO
	rejectedVO, err := svc.RejectVO(context.Background(), userID, vo.ID, RejectVOInput{
		Reason: "Not justified - scope already covered",
	})
	if err != nil {
		t.Fatalf("failed to reject VO: %v", err)
	}

	if rejectedVO.Status != VOStatusRejected {
		t.Errorf("expected status rejected, got %s", rejectedVO.Status)
	}

	// Verify contract value unchanged (Req 13.6)
	updatedContract, err := svc.GetContract(context.Background(), contract.ID)
	if err != nil {
		t.Fatalf("failed to get contract: %v", err)
	}

	if updatedContract.CurrentValue != 1000000.00 {
		t.Errorf("expected contract value unchanged at 1000000, got %.2f", updatedContract.CurrentValue)
	}
}

func TestVOFraudThreshold_Triggered(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	contract := createTestContract(t, svc, userID)

	// Create VO exceeding 15% of original value (1M * 15% = 150K)
	voInput := CreateVOInput{
		Reason:      "Major scope change",
		ScopeChange: "Complete redesign",
		PriceChange: 200000.00, // 20% > 15% threshold
	}
	vo, err := svc.CreateVariationOrder(context.Background(), userID, contract.ID, voInput)
	if err != nil {
		t.Fatalf("failed to create VO: %v", err)
	}

	// The fraud flag should be set on creation since 200K > 150K (15% of 1M)
	if !vo.FraudFlag {
		t.Error("expected fraud flag to be triggered for VO exceeding 15% threshold")
	}
}

func TestVOFraudThreshold_NotTriggered(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	contract := createTestContract(t, svc, userID)

	// Create VO within 15% threshold
	voInput := CreateVOInput{
		Reason:      "Minor adjustment",
		ScopeChange: "Small change",
		PriceChange: 100000.00, // 10% < 15% threshold
	}
	vo, err := svc.CreateVariationOrder(context.Background(), userID, contract.ID, voInput)
	if err != nil {
		t.Fatalf("failed to create VO: %v", err)
	}

	if vo.FraudFlag {
		t.Error("expected no fraud flag for VO within 15% threshold")
	}
}

func TestApproveVO_NotSubmitted(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	_, err := svc.ApproveVO(context.Background(), userID, uuid.New())
	if err == nil {
		t.Error("expected error for non-existent VO")
	}
}

func TestGetAuditTrail(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	contract := createTestContract(t, svc, userID)

	trail, err := svc.GetAuditTrail(context.Background(), contract.ID, 50, 0)
	if err != nil {
		t.Fatalf("failed to get audit trail: %v", err)
	}

	// Should have at least the contract_created entry
	if len(trail.Entries) == 0 {
		t.Error("expected at least one audit entry after contract creation")
	}
}

func TestListMilestones(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)
	userID := uuid.New()

	contract := createTestContract(t, svc, userID)

	milestones, err := svc.ListMilestones(context.Background(), contract.ID)
	if err != nil {
		t.Fatalf("failed to list milestones: %v", err)
	}

	if len(milestones) != 2 {
		t.Errorf("expected 2 milestones, got %d", len(milestones))
	}
}

func int32Ptr(v int32) *int32 {
	return &v
}
