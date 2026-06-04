package catalog

import (
	"bytes"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// --- Mock Repository ---

type mockRepository struct {
	vendorExists      bool
	materials         map[uuid.UUID]CatalogMaterial
	services          map[uuid.UUID]CatalogService
	materialSearchRes []MaterialSearchResult
	serviceSearchRes  []ServiceSearchResult
	createMaterialErr error
	createServiceErr  error
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		vendorExists: true,
		materials:    make(map[uuid.UUID]CatalogMaterial),
		services:     make(map[uuid.UUID]CatalogService),
	}
}

func (m *mockRepository) VendorExists(_ context.Context, _ uuid.UUID) error {
	if !m.vendorExists {
		return ErrVendorNotFound
	}
	return nil
}

func (m *mockRepository) CreateMaterial(_ context.Context, params CreateMaterialParams) (CatalogMaterial, error) {
	if m.createMaterialErr != nil {
		return CatalogMaterial{}, m.createMaterialErr
	}
	mat := CatalogMaterial{
		ID:                uuid.New(),
		VendorID:          params.VendorID,
		Category:          params.Category,
		Subcategory:       params.Subcategory,
		Name:              params.Name,
		Brand:             params.Brand,
		Specification:     params.Specification,
		Unit:              params.Unit,
		IndicativePrice:   params.IndicativePrice,
		Currency:          params.Currency,
		PriceValidityDays: params.PriceValidityDays,
		Status:            params.Status,
	}
	m.materials[mat.ID] = mat
	return mat, nil
}

func (m *mockRepository) GetMaterialByID(_ context.Context, id uuid.UUID) (CatalogMaterial, error) {
	mat, ok := m.materials[id]
	if !ok {
		return CatalogMaterial{}, pgx.ErrNoRows
	}
	return mat, nil
}

func (m *mockRepository) ListMaterialsByVendor(_ context.Context, params ListVendorCatalogParams) ([]CatalogMaterial, int64, error) {
	var materials []CatalogMaterial
	for _, material := range m.materials {
		if material.VendorID != params.VendorID {
			continue
		}
		materials = append(materials, material)
	}
	return materials, int64(len(materials)), nil
}

func (m *mockRepository) ApproveMaterial(_ context.Context, id uuid.UUID, _ uuid.UUID, unspsc pgtype.Text, intCat pgtype.Text) error {
	mat, ok := m.materials[id]
	if !ok {
		return pgx.ErrNoRows
	}
	mat.Status = "approved"
	mat.UnspscCode = unspsc
	mat.InternalCategory = intCat
	m.materials[id] = mat
	return nil
}

func (m *mockRepository) RejectMaterial(_ context.Context, id uuid.UUID, _ uuid.UUID, reason string) error {
	mat, ok := m.materials[id]
	if !ok {
		return pgx.ErrNoRows
	}
	mat.Status = "rejected"
	mat.RejectionReason = pgtype.Text{String: reason, Valid: true}
	m.materials[id] = mat
	return nil
}

func (m *mockRepository) DeleteMaterial(_ context.Context, vendorID uuid.UUID, id uuid.UUID) error {
	mat, ok := m.materials[id]
	if !ok || mat.VendorID != vendorID {
		return pgx.ErrNoRows
	}
	delete(m.materials, id)
	return nil
}

func (m *mockRepository) CreateService(_ context.Context, params CreateServiceParams) (CatalogService, error) {
	if m.createServiceErr != nil {
		return CatalogService{}, m.createServiceErr
	}
	svc := CatalogService{
		ID:                  uuid.New(),
		VendorID:            params.VendorID,
		Category:            params.Category,
		ServiceName:         params.ServiceName,
		ScopeDescription:    params.ScopeDescription,
		ExperienceYears:     params.ExperienceYears,
		ManpowerCapacity:    params.ManpowerCapacity,
		ServiceCoverageArea: params.ServiceCoverageArea,
		Certifications:      params.Certifications,
		Status:              params.Status,
	}
	m.services[svc.ID] = svc
	return svc, nil
}

func (m *mockRepository) GetServiceByID(_ context.Context, id uuid.UUID) (CatalogService, error) {
	svc, ok := m.services[id]
	if !ok {
		return CatalogService{}, pgx.ErrNoRows
	}
	return svc, nil
}

func (m *mockRepository) ListServicesByVendor(_ context.Context, params ListVendorCatalogParams) ([]CatalogService, int64, error) {
	var services []CatalogService
	for _, service := range m.services {
		if service.VendorID != params.VendorID {
			continue
		}
		services = append(services, service)
	}
	return services, int64(len(services)), nil
}

func (m *mockRepository) ApproveService(_ context.Context, id uuid.UUID, _ uuid.UUID, unspsc pgtype.Text, intCat pgtype.Text) error {
	svc, ok := m.services[id]
	if !ok {
		return pgx.ErrNoRows
	}
	svc.Status = "approved"
	svc.UnspscCode = unspsc
	svc.InternalCategory = intCat
	m.services[id] = svc
	return nil
}

func (m *mockRepository) RejectService(_ context.Context, id uuid.UUID, _ uuid.UUID, reason string) error {
	svc, ok := m.services[id]
	if !ok {
		return pgx.ErrNoRows
	}
	svc.Status = "rejected"
	svc.RejectionReason = pgtype.Text{String: reason, Valid: true}
	m.services[id] = svc
	return nil
}

func (m *mockRepository) DeleteService(_ context.Context, vendorID uuid.UUID, id uuid.UUID) error {
	svc, ok := m.services[id]
	if !ok || svc.VendorID != vendorID {
		return pgx.ErrNoRows
	}
	delete(m.services, id)
	return nil
}

func (m *mockRepository) SearchMaterials(_ context.Context, _ SearchMaterialsParams) ([]MaterialSearchResult, int64, error) {
	return m.materialSearchRes, int64(len(m.materialSearchRes)), nil
}

func (m *mockRepository) SearchServices(_ context.Context, _ SearchServicesParams) ([]ServiceSearchResult, int64, error) {
	return m.serviceSearchRes, int64(len(m.serviceSearchRes)), nil
}

func (m *mockRepository) ListCatalogItems(_ context.Context, _ ListCatalogParams) ([]CatalogItemRecord, int64, error) {
	var items []CatalogItemRecord
	for _, material := range m.materials {
		items = append(items, CatalogItemRecord{
			ID:       material.ID,
			VendorID: material.VendorID,
			ItemType: "material",
			Category: material.Category,
			Name:     material.Name,
			Status:   material.Status,
		})
	}
	for _, service := range m.services {
		items = append(items, CatalogItemRecord{
			ID:       service.ID,
			VendorID: service.VendorID,
			ItemType: "service",
			Category: service.Category,
			Name:     service.ServiceName,
			Status:   service.Status,
		})
	}
	return items, int64(len(items)), nil
}

func (m *mockRepository) GetCatalogItem(_ context.Context, id uuid.UUID) (CatalogItemRecord, error) {
	if material, ok := m.materials[id]; ok {
		return CatalogItemRecord{
			ID:       material.ID,
			VendorID: material.VendorID,
			ItemType: "material",
			Category: material.Category,
			Name:     material.Name,
			Status:   material.Status,
		}, nil
	}
	if service, ok := m.services[id]; ok {
		return CatalogItemRecord{
			ID:       service.ID,
			VendorID: service.VendorID,
			ItemType: "service",
			Category: service.Category,
			Name:     service.ServiceName,
			Status:   service.Status,
		}, nil
	}
	return CatalogItemRecord{}, pgx.ErrNoRows
}

// --- Tests ---

func TestAddMaterial_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	vendorID := uuid.New()
	input := AddMaterialInput{
		Category: "Electrical",
		Name:     "Cable 2.5mm",
		Unit:     "meter",
	}

	result, err := svc.AddMaterial(context.Background(), vendorID, vendorID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Category != "Electrical" {
		t.Errorf("expected category 'Electrical', got '%s'", result.Category)
	}
	if result.Status != "submitted" {
		t.Errorf("expected status 'submitted', got '%s'", result.Status)
	}
}

func TestAddMaterial_AccessDenied(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	vendorID := uuid.New()
	otherVendorID := uuid.New()
	input := AddMaterialInput{
		Category: "Electrical",
		Name:     "Cable 2.5mm",
		Unit:     "meter",
	}

	_, err := svc.AddMaterial(context.Background(), vendorID, otherVendorID, input)
	if err != ErrAccessDenied {
		t.Fatalf("expected ErrAccessDenied, got: %v", err)
	}
}

func TestAddMaterial_VendorNotFound(t *testing.T) {
	repo := newMockRepo()
	repo.vendorExists = false
	svc := NewService(repo)

	vendorID := uuid.New()
	input := AddMaterialInput{
		Category: "Electrical",
		Name:     "Cable 2.5mm",
		Unit:     "meter",
	}

	_, err := svc.AddMaterial(context.Background(), vendorID, vendorID, input)
	if err != ErrVendorNotFound {
		t.Fatalf("expected ErrVendorNotFound, got: %v", err)
	}
}

func TestAddService_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	vendorID := uuid.New()
	expYears := int32(5)
	input := AddServiceInput{
		Category:         "Construction",
		ServiceName:      "Plumbing Installation",
		ScopeDescription: "Full plumbing installation for residential buildings",
		ExperienceYears:  &expYears,
	}

	result, err := svc.AddService(context.Background(), vendorID, vendorID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ServiceName != "Plumbing Installation" {
		t.Errorf("expected service name 'Plumbing Installation', got '%s'", result.ServiceName)
	}
	if result.Status != "submitted" {
		t.Errorf("expected status 'submitted', got '%s'", result.Status)
	}
}

func TestAddService_AccessDenied(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	vendorID := uuid.New()
	otherVendorID := uuid.New()
	input := AddServiceInput{
		Category:    "Construction",
		ServiceName: "Plumbing",
	}

	_, err := svc.AddService(context.Background(), vendorID, otherVendorID, input)
	if err != ErrAccessDenied {
		t.Fatalf("expected ErrAccessDenied, got: %v", err)
	}
}

func TestApproveItem_Material(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	// Create a submitted material
	matID := uuid.New()
	repo.materials[matID] = CatalogMaterial{
		ID:     matID,
		Status: "submitted",
	}

	approverID := uuid.New()
	input := ApproveItemInput{
		UnspscCode:       "30111601",
		InternalCategory: "Electrical Cables",
	}

	err := svc.ApproveItem(context.Background(), matID, "material", approverID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify status changed
	mat := repo.materials[matID]
	if mat.Status != "approved" {
		t.Errorf("expected status 'approved', got '%s'", mat.Status)
	}
	if mat.UnspscCode.String != "30111601" {
		t.Errorf("expected UNSPSC code '30111601', got '%s'", mat.UnspscCode.String)
	}
}

func TestApproveItem_NotSubmitted(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	matID := uuid.New()
	repo.materials[matID] = CatalogMaterial{
		ID:     matID,
		Status: "draft",
	}

	err := svc.ApproveItem(context.Background(), matID, "material", uuid.New(), ApproveItemInput{})
	if err != ErrInvalidStatus {
		t.Fatalf("expected ErrInvalidStatus, got: %v", err)
	}
}

func TestApproveItem_NotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	err := svc.ApproveItem(context.Background(), uuid.New(), "material", uuid.New(), ApproveItemInput{})
	if err != ErrCatalogItemNotFound {
		t.Fatalf("expected ErrCatalogItemNotFound, got: %v", err)
	}
}

func TestRejectItem_Material(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	matID := uuid.New()
	repo.materials[matID] = CatalogMaterial{
		ID:     matID,
		Status: "submitted",
	}

	rejectorID := uuid.New()
	input := RejectItemInput{
		Reason: "Specification does not meet our standards for this category",
	}

	err := svc.RejectItem(context.Background(), matID, "material", rejectorID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mat := repo.materials[matID]
	if mat.Status != "rejected" {
		t.Errorf("expected status 'rejected', got '%s'", mat.Status)
	}
}

func TestRejectItem_ReasonTooShort(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	matID := uuid.New()
	repo.materials[matID] = CatalogMaterial{
		ID:     matID,
		Status: "submitted",
	}

	input := RejectItemInput{
		Reason: "short",
	}

	err := svc.RejectItem(context.Background(), matID, "material", uuid.New(), input)
	if err != ErrRejectionReasonRequired {
		t.Fatalf("expected ErrRejectionReasonRequired, got: %v", err)
	}
}

func TestRejectItem_Service(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	svcID := uuid.New()
	repo.services[svcID] = CatalogService{
		ID:     svcID,
		Status: "submitted",
	}

	input := RejectItemInput{
		Reason: "Service scope is too vague and needs more detail",
	}

	err := svc.RejectItem(context.Background(), svcID, "service", uuid.New(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	s := repo.services[svcID]
	if s.Status != "rejected" {
		t.Errorf("expected status 'rejected', got '%s'", s.Status)
	}
}

func TestBulkUpload_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	vendorID := uuid.New()
	csvData := "category,name,unit,brand,specification,subcategory\nElectrical,Cable 2.5mm,meter,Kabel Indo,PVC insulated copper cable,Wiring\nPlumbing,PVC Pipe 4 inch,piece,Wavin,4 inch diameter PVC pipe,Pipes\n"

	reader := bytes.NewReader([]byte(csvData))
	result, err := svc.BulkUploadMaterials(context.Background(), vendorID, vendorID, int64(len(csvData)), reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TotalRows != 2 {
		t.Errorf("expected 2 total rows, got %d", result.TotalRows)
	}
	if result.ImportedRows != 2 {
		t.Errorf("expected 2 imported rows, got %d", result.ImportedRows)
	}
	if result.SkippedRows != 0 {
		t.Errorf("expected 0 skipped rows, got %d", result.SkippedRows)
	}
}

func TestBulkUpload_ValidationErrors(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	vendorID := uuid.New()
	// Row 2 missing required 'name', Row 3 missing 'unit'
	csvData := "category,name,unit\nElectrical,,meter\nPlumbing,PVC Pipe,\n"

	reader := bytes.NewReader([]byte(csvData))
	result, err := svc.BulkUploadMaterials(context.Background(), vendorID, vendorID, int64(len(csvData)), reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TotalRows != 2 {
		t.Errorf("expected 2 total rows, got %d", result.TotalRows)
	}
	if result.SkippedRows != 2 {
		t.Errorf("expected 2 skipped rows, got %d", result.SkippedRows)
	}
	if len(result.Errors) < 2 {
		t.Errorf("expected at least 2 errors, got %d", len(result.Errors))
	}
}

func TestBulkUpload_TooLarge(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	vendorID := uuid.New()
	reader := bytes.NewReader([]byte("category,name,unit\n"))

	// Simulate file size exceeding 5MB
	_, err := svc.BulkUploadMaterials(context.Background(), vendorID, vendorID, maxBulkUploadSize+1, reader)
	if err != ErrBulkUploadTooLarge {
		t.Fatalf("expected ErrBulkUploadTooLarge, got: %v", err)
	}
}

func TestBulkUpload_AccessDenied(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	vendorID := uuid.New()
	otherVendorID := uuid.New()
	reader := bytes.NewReader([]byte("category,name,unit\n"))

	_, err := svc.BulkUploadMaterials(context.Background(), vendorID, otherVendorID, 100, reader)
	if err != ErrAccessDenied {
		t.Fatalf("expected ErrAccessDenied, got: %v", err)
	}
}

func TestSearch_Materials(t *testing.T) {
	repo := newMockRepo()
	repo.materialSearchRes = []MaterialSearchResult{
		{
			ID:         uuid.New(),
			VendorID:   uuid.New(),
			VendorName: "Test Vendor",
			Category:   "Electrical",
			Name:       "Cable 2.5mm",
			Unit:       "meter",
		},
	}
	svc := NewService(repo)

	results, total, err := svc.Search(context.Background(), SearchInput{
		Category: "Electrical",
		ItemType: "material",
		Page:     1,
		PerPage:  20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
	if results[0].ItemType != "material" {
		t.Errorf("expected item type 'material', got '%s'", results[0].ItemType)
	}
}

func TestSearch_Services(t *testing.T) {
	repo := newMockRepo()
	repo.serviceSearchRes = []ServiceSearchResult{
		{
			ID:          uuid.New(),
			VendorID:    uuid.New(),
			VendorName:  "Service Vendor",
			Category:    "Construction",
			ServiceName: "Plumbing Installation",
		},
	}
	svc := NewService(repo)

	results, total, err := svc.Search(context.Background(), SearchInput{
		Category: "Construction",
		ItemType: "service",
		Page:     1,
		PerPage:  20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
	if results[0].ItemType != "service" {
		t.Errorf("expected item type 'service', got '%s'", results[0].ItemType)
	}
}

func TestSearch_DefaultPagination(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	// Test with invalid page/perPage values
	_, _, err := svc.Search(context.Background(), SearchInput{
		Page:    0,
		PerPage: 0,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
