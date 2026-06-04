package catalog

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"
)

const (
	maxBulkUploadRows = 500
	maxBulkUploadSize = 5 * 1024 * 1024 // 5MB
	minRejectionLen   = 10
)

// Errors
var (
	ErrCatalogItemNotFound     = errors.New("catalog item not found")
	ErrAccessDenied            = errors.New("access denied: vendor data isolation violation")
	ErrItemNotEditable         = errors.New("item cannot be edited in current status")
	ErrInvalidStatus           = errors.New("invalid catalog item status")
	ErrRejectionReasonRequired = errors.New("rejection reason is required (minimum 10 characters)")
	ErrBulkUploadTooManyRows   = errors.New("bulk upload exceeds maximum of 500 rows")
	ErrBulkUploadTooLarge      = errors.New("bulk upload exceeds maximum file size of 5MB")
	ErrVendorNotFound          = errors.New("vendor not found")
)

// --- Input Types ---

type AddMaterialInput struct {
	Category          string  `json:"category" validate:"required,max=200"`
	Subcategory       string  `json:"subcategory,omitempty" validate:"omitempty,max=200"`
	Name              string  `json:"name" validate:"required,max=200"`
	Brand             string  `json:"brand,omitempty" validate:"omitempty,max=200"`
	Specification     string  `json:"specification,omitempty" validate:"omitempty,max=1000"`
	Unit              string  `json:"unit" validate:"required,max=50"`
	IndicativePrice   *string `json:"indicative_price,omitempty"`
	Currency          string  `json:"currency,omitempty" validate:"omitempty,max=10"`
	PriceValidityDays *int32  `json:"price_validity_days,omitempty"`
}

type AddServiceInput struct {
	Category            string `json:"category" validate:"required,max=200"`
	ServiceName         string `json:"service_name" validate:"required,max=200"`
	ScopeDescription    string `json:"scope_description,omitempty" validate:"omitempty,max=2000"`
	ExperienceYears     *int32 `json:"experience_years,omitempty" validate:"omitempty,min=0"`
	ManpowerCapacity    *int32 `json:"manpower_capacity,omitempty" validate:"omitempty,min=0"`
	ServiceCoverageArea string `json:"service_coverage_area,omitempty"`
	Certifications      string `json:"certifications,omitempty"`
}

type ApproveItemInput struct {
	UnspscCode       string `json:"unspsc_code,omitempty" validate:"omitempty,max=20"`
	InternalCategory string `json:"internal_category,omitempty" validate:"omitempty,max=200"`
}

type RejectItemInput struct {
	Reason string `json:"reason" validate:"required,min=10"`
}

type SearchInput struct {
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Brand       string `json:"brand"`
	Keyword     string `json:"keyword"`
	ItemType    string `json:"item_type"` // "material", "service", or "" for both
	Page        int    `json:"page"`
	PerPage     int    `json:"per_page"`
}

type ListCatalogInput struct {
	Search   string `json:"search"`
	Status   string `json:"status"`
	ItemType string `json:"item_type"`
	VendorID string `json:"vendor_id"`
	Page     int    `json:"page"`
	PerPage  int    `json:"per_page"`
}

type BulkUploadResult struct {
	TotalRows    int                `json:"total_rows"`
	ImportedRows int                `json:"imported_rows"`
	SkippedRows  int                `json:"skipped_rows"`
	Errors       []BulkRowError     `json:"errors,omitempty"`
	Items        []MaterialResponse `json:"items,omitempty"`
}

type BulkRowError struct {
	Row    int    `json:"row"`
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// --- Response Types ---

type MaterialResponse struct {
	ID                uuid.UUID `json:"id"`
	VendorID          uuid.UUID `json:"vendor_id"`
	Category          string    `json:"category"`
	Subcategory       *string   `json:"subcategory,omitempty"`
	Name              string    `json:"name"`
	Brand             *string   `json:"brand,omitempty"`
	Specification     *string   `json:"specification,omitempty"`
	Unit              string    `json:"unit"`
	IndicativePrice   *string   `json:"indicative_price,omitempty"`
	Currency          *string   `json:"currency,omitempty"`
	PriceValidityDays *int32    `json:"price_validity_days,omitempty"`
	Status            string    `json:"status"`
	RejectionReason   *string   `json:"rejection_reason,omitempty"`
	UnspscCode        *string   `json:"unspsc_code,omitempty"`
	InternalCategory  *string   `json:"internal_category,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type ServiceResponse struct {
	ID                  uuid.UUID `json:"id"`
	VendorID            uuid.UUID `json:"vendor_id"`
	Category            string    `json:"category"`
	ServiceName         string    `json:"service_name"`
	ScopeDescription    *string   `json:"scope_description,omitempty"`
	ExperienceYears     *int32    `json:"experience_years,omitempty"`
	ManpowerCapacity    *int32    `json:"manpower_capacity,omitempty"`
	ServiceCoverageArea *string   `json:"service_coverage_area,omitempty"`
	Certifications      *string   `json:"certifications,omitempty"`
	Status              string    `json:"status"`
	RejectionReason     *string   `json:"rejection_reason,omitempty"`
	UnspscCode          *string   `json:"unspsc_code,omitempty"`
	InternalCategory    *string   `json:"internal_category,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type CatalogItemResponse struct {
	ID                uuid.UUID  `json:"id"`
	VendorID          uuid.UUID  `json:"vendor_id"`
	VendorName        *string    `json:"vendor_name,omitempty"`
	ItemType          string     `json:"item_type"`
	Category          string     `json:"category"`
	Subcategory       *string    `json:"subcategory,omitempty"`
	Name              string     `json:"name"`
	Brand             *string    `json:"brand,omitempty"`
	Specification     *string    `json:"specification,omitempty"`
	Unit              *string    `json:"unit,omitempty"`
	IndicativePrice   *string    `json:"indicative_price,omitempty"`
	Currency          *string    `json:"currency,omitempty"`
	PriceValidityDays *int32     `json:"price_validity_days,omitempty"`
	ScopeDescription  *string    `json:"scope_description,omitempty"`
	ExperienceYears   *int32     `json:"experience_years,omitempty"`
	ManpowerCapacity  *int32     `json:"manpower_capacity,omitempty"`
	CoverageArea      *string    `json:"service_coverage_area,omitempty"`
	Certifications    *string    `json:"certifications,omitempty"`
	Status            string     `json:"status"`
	RejectionReason   *string    `json:"rejection_reason,omitempty"`
	UnspscCode        *string    `json:"unspsc_code,omitempty"`
	InternalCategory  *string    `json:"internal_category,omitempty"`
	ApprovedBy        *uuid.UUID `json:"approved_by,omitempty"`
	ApprovedAt        *time.Time `json:"approved_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type SearchResultItem struct {
	ID            uuid.UUID `json:"id"`
	ItemType      string    `json:"item_type"` // "material" or "service"
	VendorID      uuid.UUID `json:"vendor_id"`
	VendorName    string    `json:"vendor_name"`
	Category      string    `json:"category"`
	Name          string    `json:"name"`
	Brand         *string   `json:"brand,omitempty"`
	Specification *string   `json:"specification,omitempty"`
	Unit          *string   `json:"unit,omitempty"`
	UnspscCode    *string   `json:"unspsc_code,omitempty"`
}

// --- Service Interface ---

type Service interface {
	AddMaterial(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddMaterialInput) (*MaterialResponse, error)
	ListMaterials(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input ListCatalogInput) ([]MaterialResponse, int64, int, int, error)
	BulkUploadMaterials(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, fileSize int64, reader io.Reader) (*BulkUploadResult, error)
	DeleteMaterial(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, materialID uuid.UUID) error
	AddService(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddServiceInput) (*ServiceResponse, error)
	ListServices(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input ListCatalogInput) ([]ServiceResponse, int64, int, int, error)
	DeleteService(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, serviceID uuid.UUID) error
	ApproveItem(ctx context.Context, itemID uuid.UUID, itemType string, approverID uuid.UUID, input ApproveItemInput) error
	RejectItem(ctx context.Context, itemID uuid.UUID, itemType string, rejectorID uuid.UUID, input RejectItemInput) error
	Search(ctx context.Context, input SearchInput) ([]SearchResultItem, int64, error)
	ListCatalogItems(ctx context.Context, input ListCatalogInput) ([]CatalogItemResponse, int64, int, int, error)
	GetCatalogItem(ctx context.Context, itemID uuid.UUID) (*CatalogItemResponse, error)
}

// --- Service Implementation ---

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// AddMaterial adds a material catalog item for a vendor.
func (s *service) AddMaterial(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddMaterialInput) (*MaterialResponse, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}

	// Verify vendor exists
	if err := s.repo.VendorExists(ctx, vendorID); err != nil {
		return nil, ErrVendorNotFound
	}

	var indicativePrice pgtype.Numeric
	if input.IndicativePrice != nil && *input.IndicativePrice != "" {
		indicativePrice = pgtype.Numeric{Valid: true}
		if err := indicativePrice.Scan(*input.IndicativePrice); err != nil {
			return nil, fmt.Errorf("invalid indicative price: %w", err)
		}
	}

	var priceValidityDays pgtype.Int4
	if input.PriceValidityDays != nil {
		priceValidityDays = pgtype.Int4{Int32: *input.PriceValidityDays, Valid: true}
	}

	material, err := s.repo.CreateMaterial(ctx, CreateMaterialParams{
		VendorID:          vendorID,
		Category:          input.Category,
		Subcategory:       toPgText(input.Subcategory),
		Name:              input.Name,
		Brand:             toPgText(input.Brand),
		Specification:     toPgText(input.Specification),
		Unit:              input.Unit,
		IndicativePrice:   indicativePrice,
		Currency:          toPgText(input.Currency),
		PriceValidityDays: priceValidityDays,
		Status:            "submitted",
	})
	if err != nil {
		return nil, fmt.Errorf("creating material: %w", err)
	}

	log.Info().Str("vendor_id", vendorID.String()).Str("material_id", material.ID.String()).Msg("catalog material added")
	return toMaterialResponse(material), nil
}

func (s *service) ListMaterials(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input ListCatalogInput) ([]MaterialResponse, int64, int, int, error) {
	if vendorID != callerVendorID {
		return nil, 0, 0, 0, ErrAccessDenied
	}
	if err := s.repo.VendorExists(ctx, vendorID); err != nil {
		return nil, 0, 0, 0, ErrVendorNotFound
	}

	page, perPage, offset := normalizePagination(input.Page, input.PerPage)
	materials, total, err := s.repo.ListMaterialsByVendor(ctx, ListVendorCatalogParams{
		VendorID: vendorID,
		Search:   input.Search,
		Status:   input.Status,
		Limit:    int32(perPage),
		Offset:   int32(offset),
	})
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("listing materials: %w", err)
	}

	responses := make([]MaterialResponse, 0, len(materials))
	for _, material := range materials {
		responses = append(responses, *toMaterialResponse(material))
	}
	return responses, total, page, perPage, nil
}

// BulkUploadMaterials processes a CSV file of materials for bulk upload.
func (s *service) BulkUploadMaterials(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, fileSize int64, reader io.Reader) (*BulkUploadResult, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}

	// Verify vendor exists
	if err := s.repo.VendorExists(ctx, vendorID); err != nil {
		return nil, ErrVendorNotFound
	}

	// Check file size
	if fileSize > maxBulkUploadSize {
		return nil, ErrBulkUploadTooLarge
	}

	// Parse CSV
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true

	// Read header row
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading CSV header: %w", err)
	}

	// Map header columns
	colMap := mapCSVColumns(header)

	result := &BulkUploadResult{}
	var items []MaterialResponse
	rowNum := 1 // Start at 1 (after header)

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, BulkRowError{
				Row:    rowNum + 1,
				Field:  "",
				Reason: fmt.Sprintf("CSV parse error: %v", err),
			})
			rowNum++
			continue
		}

		rowNum++
		result.TotalRows++

		// Check max rows
		if result.TotalRows > maxBulkUploadRows {
			return nil, ErrBulkUploadTooManyRows
		}

		// Validate and create material from row
		material, rowErrors := s.processCSVRow(ctx, vendorID, record, colMap, rowNum)
		if len(rowErrors) > 0 {
			result.Errors = append(result.Errors, rowErrors...)
			result.SkippedRows++
			continue
		}

		items = append(items, *material)
		result.ImportedRows++
	}

	result.Items = items
	log.Info().
		Str("vendor_id", vendorID.String()).
		Int("total", result.TotalRows).
		Int("imported", result.ImportedRows).
		Int("skipped", result.SkippedRows).
		Msg("bulk upload completed")

	return result, nil
}

func (s *service) DeleteMaterial(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, materialID uuid.UUID) error {
	if vendorID != callerVendorID {
		return ErrAccessDenied
	}
	if err := s.repo.DeleteMaterial(ctx, vendorID, materialID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCatalogItemNotFound
		}
		return fmt.Errorf("deleting material: %w", err)
	}
	return nil
}

// processCSVRow validates and creates a material from a CSV row.
func (s *service) processCSVRow(ctx context.Context, vendorID uuid.UUID, record []string, colMap map[string]int, rowNum int) (*MaterialResponse, []BulkRowError) {
	var rowErrors []BulkRowError

	getCol := func(name string) string {
		idx, ok := colMap[name]
		if !ok || idx >= len(record) {
			return ""
		}
		return strings.TrimSpace(record[idx])
	}

	category := getCol("category")
	name := getCol("name")
	unit := getCol("unit")

	// Required field validation
	if category == "" {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "category", Reason: "category is required"})
	}
	if name == "" {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "name", Reason: "name is required"})
	}
	if unit == "" {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "unit", Reason: "unit is required"})
	}

	// Length validation
	if len(category) > 200 {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "category", Reason: "category exceeds 200 characters"})
	}
	if len(name) > 200 {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "name", Reason: "name exceeds 200 characters"})
	}

	subcategory := getCol("subcategory")
	if len(subcategory) > 200 {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "subcategory", Reason: "subcategory exceeds 200 characters"})
	}

	brand := getCol("brand")
	if len(brand) > 200 {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "brand", Reason: "brand exceeds 200 characters"})
	}

	specification := getCol("specification")
	if len(specification) > 1000 {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "specification", Reason: "specification exceeds 1000 characters"})
	}

	if len(unit) > 50 {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "unit", Reason: "unit exceeds 50 characters"})
	}

	if len(rowErrors) > 0 {
		return nil, rowErrors
	}

	// Parse optional price
	var indicativePrice pgtype.Numeric
	priceStr := getCol("indicative_price")
	if priceStr != "" {
		if _, err := strconv.ParseFloat(priceStr, 64); err != nil {
			rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "indicative_price", Reason: "invalid numeric value"})
			return nil, rowErrors
		}
		indicativePrice = pgtype.Numeric{Valid: true}
		_ = indicativePrice.Scan(priceStr)
	}

	currency := getCol("currency")
	var priceValidityDays pgtype.Int4
	pvdStr := getCol("price_validity_days")
	if pvdStr != "" {
		pvd, err := strconv.ParseInt(pvdStr, 10, 32)
		if err != nil {
			rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "price_validity_days", Reason: "invalid integer value"})
			return nil, rowErrors
		}
		priceValidityDays = pgtype.Int4{Int32: int32(pvd), Valid: true}
	}

	material, err := s.repo.CreateMaterial(ctx, CreateMaterialParams{
		VendorID:          vendorID,
		Category:          category,
		Subcategory:       toPgText(subcategory),
		Name:              name,
		Brand:             toPgText(brand),
		Specification:     toPgText(specification),
		Unit:              unit,
		IndicativePrice:   indicativePrice,
		Currency:          toPgText(currency),
		PriceValidityDays: priceValidityDays,
		Status:            "submitted",
	})
	if err != nil {
		rowErrors = append(rowErrors, BulkRowError{Row: rowNum, Field: "", Reason: fmt.Sprintf("database error: %v", err)})
		return nil, rowErrors
	}

	return toMaterialResponse(material), nil
}

// AddService adds a service catalog entry for a vendor.
func (s *service) AddService(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddServiceInput) (*ServiceResponse, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}

	// Verify vendor exists
	if err := s.repo.VendorExists(ctx, vendorID); err != nil {
		return nil, ErrVendorNotFound
	}

	var experienceYears pgtype.Int4
	if input.ExperienceYears != nil {
		experienceYears = pgtype.Int4{Int32: *input.ExperienceYears, Valid: true}
	}

	var manpowerCapacity pgtype.Int4
	if input.ManpowerCapacity != nil {
		manpowerCapacity = pgtype.Int4{Int32: *input.ManpowerCapacity, Valid: true}
	}

	svc, err := s.repo.CreateService(ctx, CreateServiceParams{
		VendorID:            vendorID,
		Category:            input.Category,
		ServiceName:         input.ServiceName,
		ScopeDescription:    toPgText(input.ScopeDescription),
		ExperienceYears:     experienceYears,
		ManpowerCapacity:    manpowerCapacity,
		ServiceCoverageArea: toPgText(input.ServiceCoverageArea),
		Certifications:      toPgText(input.Certifications),
		Status:              "submitted",
	})
	if err != nil {
		return nil, fmt.Errorf("creating service: %w", err)
	}

	log.Info().Str("vendor_id", vendorID.String()).Str("service_id", svc.ID.String()).Msg("catalog service added")
	return toServiceResponse(svc), nil
}

func (s *service) ListServices(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input ListCatalogInput) ([]ServiceResponse, int64, int, int, error) {
	if vendorID != callerVendorID {
		return nil, 0, 0, 0, ErrAccessDenied
	}
	if err := s.repo.VendorExists(ctx, vendorID); err != nil {
		return nil, 0, 0, 0, ErrVendorNotFound
	}

	page, perPage, offset := normalizePagination(input.Page, input.PerPage)
	services, total, err := s.repo.ListServicesByVendor(ctx, ListVendorCatalogParams{
		VendorID: vendorID,
		Search:   input.Search,
		Status:   input.Status,
		Limit:    int32(perPage),
		Offset:   int32(offset),
	})
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("listing services: %w", err)
	}

	responses := make([]ServiceResponse, 0, len(services))
	for _, catalogService := range services {
		responses = append(responses, *toServiceResponse(catalogService))
	}
	return responses, total, page, perPage, nil
}

func (s *service) DeleteService(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, serviceID uuid.UUID) error {
	if vendorID != callerVendorID {
		return ErrAccessDenied
	}
	if err := s.repo.DeleteService(ctx, vendorID, serviceID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCatalogItemNotFound
		}
		return fmt.Errorf("deleting service: %w", err)
	}
	return nil
}

// ApproveItem approves a catalog item (material or service) with optional UNSPSC mapping.
func (s *service) ApproveItem(ctx context.Context, itemID uuid.UUID, itemType string, approverID uuid.UUID, input ApproveItemInput) error {
	switch itemType {
	case "material":
		item, err := s.repo.GetMaterialByID(ctx, itemID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrCatalogItemNotFound
			}
			return fmt.Errorf("getting material: %w", err)
		}
		if item.Status != "submitted" {
			return ErrInvalidStatus
		}
		if err := s.repo.ApproveMaterial(ctx, itemID, approverID, toPgText(input.UnspscCode), toPgText(input.InternalCategory)); err != nil {
			return fmt.Errorf("approving material: %w", err)
		}
	case "service":
		item, err := s.repo.GetServiceByID(ctx, itemID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrCatalogItemNotFound
			}
			return fmt.Errorf("getting service: %w", err)
		}
		if item.Status != "submitted" {
			return ErrInvalidStatus
		}
		if err := s.repo.ApproveService(ctx, itemID, approverID, toPgText(input.UnspscCode), toPgText(input.InternalCategory)); err != nil {
			return fmt.Errorf("approving service: %w", err)
		}
	default:
		return ErrCatalogItemNotFound
	}

	log.Info().Str("item_id", itemID.String()).Str("type", itemType).Str("approver", approverID.String()).Msg("catalog item approved")
	return nil
}

// RejectItem rejects a catalog item with a mandatory reason.
func (s *service) RejectItem(ctx context.Context, itemID uuid.UUID, itemType string, rejectorID uuid.UUID, input RejectItemInput) error {
	if len(strings.TrimSpace(input.Reason)) < minRejectionLen {
		return ErrRejectionReasonRequired
	}

	switch itemType {
	case "material":
		item, err := s.repo.GetMaterialByID(ctx, itemID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrCatalogItemNotFound
			}
			return fmt.Errorf("getting material: %w", err)
		}
		if item.Status != "submitted" {
			return ErrInvalidStatus
		}
		if err := s.repo.RejectMaterial(ctx, itemID, rejectorID, input.Reason); err != nil {
			return fmt.Errorf("rejecting material: %w", err)
		}
	case "service":
		item, err := s.repo.GetServiceByID(ctx, itemID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrCatalogItemNotFound
			}
			return fmt.Errorf("getting service: %w", err)
		}
		if item.Status != "submitted" {
			return ErrInvalidStatus
		}
		if err := s.repo.RejectService(ctx, itemID, rejectorID, input.Reason); err != nil {
			return fmt.Errorf("rejecting service: %w", err)
		}
	default:
		return ErrCatalogItemNotFound
	}

	log.Info().Str("item_id", itemID.String()).Str("type", itemType).Str("rejector", rejectorID.String()).Msg("catalog item rejected")
	return nil
}

// Search searches for approved catalog items by category, subcategory, brand, keyword.
func (s *service) Search(ctx context.Context, input SearchInput) ([]SearchResultItem, int64, error) {
	if input.Page < 1 {
		input.Page = 1
	}
	if input.PerPage < 1 || input.PerPage > 100 {
		input.PerPage = 20
	}

	offset := (input.Page - 1) * input.PerPage
	var results []SearchResultItem
	var totalCount int64

	// Search materials
	if input.ItemType == "" || input.ItemType == "material" {
		materials, count, err := s.repo.SearchMaterials(ctx, SearchMaterialsParams{
			Category:    input.Category,
			Subcategory: input.Subcategory,
			Brand:       input.Brand,
			Keyword:     input.Keyword,
			Limit:       int32(input.PerPage),
			Offset:      int32(offset),
		})
		if err != nil {
			return nil, 0, fmt.Errorf("searching materials: %w", err)
		}
		for _, m := range materials {
			results = append(results, SearchResultItem{
				ID:            m.ID,
				ItemType:      "material",
				VendorID:      m.VendorID,
				VendorName:    m.VendorName,
				Category:      m.Category,
				Name:          m.Name,
				Brand:         fromPgText(m.Brand),
				Specification: fromPgText(m.Specification),
				Unit:          strPtr(m.Unit),
				UnspscCode:    fromPgText(m.UnspscCode),
			})
		}
		totalCount += count
	}

	// Search services
	if input.ItemType == "" || input.ItemType == "service" {
		services, count, err := s.repo.SearchServices(ctx, SearchServicesParams{
			Category: input.Category,
			Keyword:  input.Keyword,
			Limit:    int32(input.PerPage),
			Offset:   int32(offset),
		})
		if err != nil {
			return nil, 0, fmt.Errorf("searching services: %w", err)
		}
		for _, svc := range services {
			results = append(results, SearchResultItem{
				ID:            svc.ID,
				ItemType:      "service",
				VendorID:      svc.VendorID,
				VendorName:    svc.VendorName,
				Category:      svc.Category,
				Name:          svc.ServiceName,
				Specification: fromPgText(svc.ScopeDescription),
				UnspscCode:    fromPgText(svc.UnspscCode),
			})
		}
		totalCount += count
	}

	return results, totalCount, nil
}

func (s *service) ListCatalogItems(ctx context.Context, input ListCatalogInput) ([]CatalogItemResponse, int64, int, int, error) {
	page, perPage, offset := normalizePagination(input.Page, input.PerPage)

	var vendorID pgtype.UUID
	if input.VendorID != "" {
		parsed, err := uuid.Parse(input.VendorID)
		if err != nil {
			return nil, 0, 0, 0, fmt.Errorf("invalid vendor_id: %w", err)
		}
		vendorID = pgtype.UUID{Bytes: parsed, Valid: true}
	}

	items, total, err := s.repo.ListCatalogItems(ctx, ListCatalogParams{
		Search:   input.Search,
		Status:   input.Status,
		ItemType: input.ItemType,
		VendorID: vendorID,
		Limit:    int32(perPage),
		Offset:   int32(offset),
	})
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("listing catalog items: %w", err)
	}

	responses := make([]CatalogItemResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, toCatalogItemResponse(item))
	}
	return responses, total, page, perPage, nil
}

func (s *service) GetCatalogItem(ctx context.Context, itemID uuid.UUID) (*CatalogItemResponse, error) {
	item, err := s.repo.GetCatalogItem(ctx, itemID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCatalogItemNotFound
		}
		return nil, fmt.Errorf("getting catalog item: %w", err)
	}
	response := toCatalogItemResponse(item)
	return &response, nil
}

// --- Helper Functions ---

func normalizePagination(page int, perPage int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return page, perPage, (page - 1) * perPage
}

func mapCSVColumns(header []string) map[string]int {
	colMap := make(map[string]int)
	for i, col := range header {
		normalized := strings.ToLower(strings.TrimSpace(col))
		colMap[normalized] = i
	}
	return colMap
}

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func fromPgInt4(i pgtype.Int4) *int32 {
	if !i.Valid {
		return nil
	}
	return &i.Int32
}

func fromPgUUID(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	value := uuid.UUID(id.Bytes)
	return &value
}

func fromPgTimestamp(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func fromPgNumeric(n pgtype.Numeric) *string {
	if !n.Valid {
		return nil
	}
	// Convert numeric to string representation
	val, err := n.Value()
	if err != nil || val == nil {
		return nil
	}
	s := fmt.Sprintf("%v", val)
	return &s
}

func strPtr(s string) *string {
	return &s
}

func toMaterialResponse(m CatalogMaterial) *MaterialResponse {
	return &MaterialResponse{
		ID:                m.ID,
		VendorID:          m.VendorID,
		Category:          m.Category,
		Subcategory:       fromPgText(m.Subcategory),
		Name:              m.Name,
		Brand:             fromPgText(m.Brand),
		Specification:     fromPgText(m.Specification),
		Unit:              m.Unit,
		IndicativePrice:   fromPgNumeric(m.IndicativePrice),
		Currency:          fromPgText(m.Currency),
		PriceValidityDays: fromPgInt4(m.PriceValidityDays),
		Status:            m.Status,
		RejectionReason:   fromPgText(m.RejectionReason),
		UnspscCode:        fromPgText(m.UnspscCode),
		InternalCategory:  fromPgText(m.InternalCategory),
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

func toServiceResponse(s CatalogService) *ServiceResponse {
	return &ServiceResponse{
		ID:                  s.ID,
		VendorID:            s.VendorID,
		Category:            s.Category,
		ServiceName:         s.ServiceName,
		ScopeDescription:    fromPgText(s.ScopeDescription),
		ExperienceYears:     fromPgInt4(s.ExperienceYears),
		ManpowerCapacity:    fromPgInt4(s.ManpowerCapacity),
		ServiceCoverageArea: fromPgText(s.ServiceCoverageArea),
		Certifications:      fromPgText(s.Certifications),
		Status:              s.Status,
		RejectionReason:     fromPgText(s.RejectionReason),
		UnspscCode:          fromPgText(s.UnspscCode),
		InternalCategory:    fromPgText(s.InternalCategory),
		CreatedAt:           s.CreatedAt,
		UpdatedAt:           s.UpdatedAt,
	}
}

func toCatalogItemResponse(item CatalogItemRecord) CatalogItemResponse {
	return CatalogItemResponse{
		ID:                item.ID,
		VendorID:          item.VendorID,
		VendorName:        fromPgText(item.VendorName),
		ItemType:          item.ItemType,
		Category:          item.Category,
		Subcategory:       fromPgText(item.Subcategory),
		Name:              item.Name,
		Brand:             fromPgText(item.Brand),
		Specification:     fromPgText(item.Specification),
		Unit:              fromPgText(item.Unit),
		IndicativePrice:   fromPgNumeric(item.IndicativePrice),
		Currency:          fromPgText(item.Currency),
		PriceValidityDays: fromPgInt4(item.PriceValidityDays),
		ScopeDescription:  fromPgText(item.ScopeDescription),
		ExperienceYears:   fromPgInt4(item.ExperienceYears),
		ManpowerCapacity:  fromPgInt4(item.ManpowerCapacity),
		CoverageArea:      fromPgText(item.CoverageArea),
		Certifications:    fromPgText(item.Certifications),
		Status:            item.Status,
		RejectionReason:   fromPgText(item.RejectionReason),
		UnspscCode:        fromPgText(item.UnspscCode),
		InternalCategory:  fromPgText(item.InternalCategory),
		ApprovedBy:        fromPgUUID(item.ApprovedBy),
		ApprovedAt:        fromPgTimestamp(item.ApprovedAt),
		CreatedAt:         item.CreatedAt,
		UpdatedAt:         item.UpdatedAt,
	}
}
