package catalog

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// --- Domain Models ---

type CatalogMaterial struct {
	ID                uuid.UUID          `json:"id"`
	VendorID          uuid.UUID          `json:"vendor_id"`
	Category          string             `json:"category"`
	Subcategory       pgtype.Text        `json:"subcategory"`
	Name              string             `json:"name"`
	Brand             pgtype.Text        `json:"brand"`
	Specification     pgtype.Text        `json:"specification"`
	Unit              string             `json:"unit"`
	IndicativePrice   pgtype.Numeric     `json:"indicative_price"`
	Currency          pgtype.Text        `json:"currency"`
	PriceValidityDays pgtype.Int4        `json:"price_validity_days"`
	Status            string             `json:"status"`
	RejectionReason   pgtype.Text        `json:"rejection_reason"`
	UnspscCode        pgtype.Text        `json:"unspsc_code"`
	InternalCategory  pgtype.Text        `json:"internal_category"`
	ApprovedBy        pgtype.UUID        `json:"approved_by"`
	ApprovedAt        pgtype.Timestamptz `json:"approved_at"`
	RejectedBy        pgtype.UUID        `json:"rejected_by"`
	RejectedAt        pgtype.Timestamptz `json:"rejected_at"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

type CatalogService struct {
	ID                  uuid.UUID          `json:"id"`
	VendorID            uuid.UUID          `json:"vendor_id"`
	Category            string             `json:"category"`
	ServiceName         string             `json:"service_name"`
	ScopeDescription    pgtype.Text        `json:"scope_description"`
	ExperienceYears     pgtype.Int4        `json:"experience_years"`
	ManpowerCapacity    pgtype.Int4        `json:"manpower_capacity"`
	ServiceCoverageArea pgtype.Text        `json:"service_coverage_area"`
	Certifications      pgtype.Text        `json:"certifications"`
	Status              string             `json:"status"`
	RejectionReason     pgtype.Text        `json:"rejection_reason"`
	UnspscCode          pgtype.Text        `json:"unspsc_code"`
	InternalCategory    pgtype.Text        `json:"internal_category"`
	ApprovedBy          pgtype.UUID        `json:"approved_by"`
	ApprovedAt          pgtype.Timestamptz `json:"approved_at"`
	RejectedBy          pgtype.UUID        `json:"rejected_by"`
	RejectedAt          pgtype.Timestamptz `json:"rejected_at"`
	CreatedAt           time.Time          `json:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"`
}

type MaterialSearchResult struct {
	ID            uuid.UUID   `json:"id"`
	VendorID      uuid.UUID   `json:"vendor_id"`
	VendorName    string      `json:"vendor_name"`
	Category      string      `json:"category"`
	Subcategory   pgtype.Text `json:"subcategory"`
	Name          string      `json:"name"`
	Brand         pgtype.Text `json:"brand"`
	Specification pgtype.Text `json:"specification"`
	Unit          string      `json:"unit"`
	UnspscCode    pgtype.Text `json:"unspsc_code"`
}

type ServiceSearchResult struct {
	ID               uuid.UUID   `json:"id"`
	VendorID         uuid.UUID   `json:"vendor_id"`
	VendorName       string      `json:"vendor_name"`
	Category         string      `json:"category"`
	ServiceName      string      `json:"service_name"`
	ScopeDescription pgtype.Text `json:"scope_description"`
	UnspscCode       pgtype.Text `json:"unspsc_code"`
}

type CatalogItemRecord struct {
	ID                uuid.UUID          `json:"id"`
	VendorID          uuid.UUID          `json:"vendor_id"`
	VendorName        pgtype.Text        `json:"vendor_name"`
	ItemType          string             `json:"item_type"`
	Category          string             `json:"category"`
	Subcategory       pgtype.Text        `json:"subcategory"`
	Name              string             `json:"name"`
	Brand             pgtype.Text        `json:"brand"`
	Specification     pgtype.Text        `json:"specification"`
	Unit              pgtype.Text        `json:"unit"`
	IndicativePrice   pgtype.Numeric     `json:"indicative_price"`
	Currency          pgtype.Text        `json:"currency"`
	PriceValidityDays pgtype.Int4        `json:"price_validity_days"`
	ScopeDescription  pgtype.Text        `json:"scope_description"`
	ExperienceYears   pgtype.Int4        `json:"experience_years"`
	ManpowerCapacity  pgtype.Int4        `json:"manpower_capacity"`
	CoverageArea      pgtype.Text        `json:"service_coverage_area"`
	Certifications    pgtype.Text        `json:"certifications"`
	Status            string             `json:"status"`
	RejectionReason   pgtype.Text        `json:"rejection_reason"`
	UnspscCode        pgtype.Text        `json:"unspsc_code"`
	InternalCategory  pgtype.Text        `json:"internal_category"`
	ApprovedBy        pgtype.UUID        `json:"approved_by"`
	ApprovedAt        pgtype.Timestamptz `json:"approved_at"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

// --- Repository Params ---

type CreateMaterialParams struct {
	VendorID          uuid.UUID
	Category          string
	Subcategory       pgtype.Text
	Name              string
	Brand             pgtype.Text
	Specification     pgtype.Text
	Unit              string
	IndicativePrice   pgtype.Numeric
	Currency          pgtype.Text
	PriceValidityDays pgtype.Int4
	Status            string
}

type CreateServiceParams struct {
	VendorID            uuid.UUID
	Category            string
	ServiceName         string
	ScopeDescription    pgtype.Text
	ExperienceYears     pgtype.Int4
	ManpowerCapacity    pgtype.Int4
	ServiceCoverageArea pgtype.Text
	Certifications      pgtype.Text
	Status              string
}

type SearchMaterialsParams struct {
	Category    string
	Subcategory string
	Brand       string
	Keyword     string
	Limit       int32
	Offset      int32
}

type SearchServicesParams struct {
	Category string
	Keyword  string
	Limit    int32
	Offset   int32
}

type ListCatalogParams struct {
	Search   string
	Status   string
	ItemType string
	VendorID pgtype.UUID
	Limit    int32
	Offset   int32
}

type ListVendorCatalogParams struct {
	VendorID uuid.UUID
	Search   string
	Status   string
	Limit    int32
	Offset   int32
}

// --- Repository Interface ---

type Repository interface {
	VendorExists(ctx context.Context, vendorID uuid.UUID) error
	CreateMaterial(ctx context.Context, params CreateMaterialParams) (CatalogMaterial, error)
	GetMaterialByID(ctx context.Context, id uuid.UUID) (CatalogMaterial, error)
	ListMaterialsByVendor(ctx context.Context, params ListVendorCatalogParams) ([]CatalogMaterial, int64, error)
	ApproveMaterial(ctx context.Context, id uuid.UUID, approverID uuid.UUID, unspscCode pgtype.Text, internalCategory pgtype.Text) error
	RejectMaterial(ctx context.Context, id uuid.UUID, rejectorID uuid.UUID, reason string) error
	DeleteMaterial(ctx context.Context, vendorID uuid.UUID, id uuid.UUID) error
	CreateService(ctx context.Context, params CreateServiceParams) (CatalogService, error)
	GetServiceByID(ctx context.Context, id uuid.UUID) (CatalogService, error)
	ListServicesByVendor(ctx context.Context, params ListVendorCatalogParams) ([]CatalogService, int64, error)
	ApproveService(ctx context.Context, id uuid.UUID, approverID uuid.UUID, unspscCode pgtype.Text, internalCategory pgtype.Text) error
	RejectService(ctx context.Context, id uuid.UUID, rejectorID uuid.UUID, reason string) error
	DeleteService(ctx context.Context, vendorID uuid.UUID, id uuid.UUID) error
	SearchMaterials(ctx context.Context, params SearchMaterialsParams) ([]MaterialSearchResult, int64, error)
	SearchServices(ctx context.Context, params SearchServicesParams) ([]ServiceSearchResult, int64, error)
	ListCatalogItems(ctx context.Context, params ListCatalogParams) ([]CatalogItemRecord, int64, error)
	GetCatalogItem(ctx context.Context, id uuid.UUID) (CatalogItemRecord, error)
}

// --- Repository Implementation ---

type repository struct {
	db dbExecutor
}

type dbExecutor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// NewRepository creates a new catalog repository.
// It accepts the shared pool because pgx.Conn is not safe for concurrent request handling.
func NewRepository(db dbExecutor) Repository {
	return &repository{db: db}
}

func (r *repository) VendorExists(ctx context.Context, vendorID uuid.UUID) error {
	var exists bool
	err := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM vendors WHERE id = $1::uuid)", vendorID.String()).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return ErrVendorNotFound
	}
	return nil
}

func (r *repository) CreateMaterial(ctx context.Context, params CreateMaterialParams) (CatalogMaterial, error) {
	var m CatalogMaterial
	err := r.db.QueryRow(ctx, `
		INSERT INTO catalog_materials (
			vendor_id, category, subcategory, name, brand, specification,
			unit, indicative_price, currency, price_validity_days, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, vendor_id, category, subcategory, name, brand, specification,
			unit, indicative_price, currency, price_validity_days, status,
			rejection_reason, unspsc_code, internal_category,
			approved_by, approved_at, rejected_by, rejected_at, created_at, updated_at`,
		params.VendorID, params.Category, params.Subcategory, params.Name,
		params.Brand, params.Specification, params.Unit, params.IndicativePrice,
		params.Currency, params.PriceValidityDays, params.Status,
	).Scan(
		&m.ID, &m.VendorID, &m.Category, &m.Subcategory, &m.Name, &m.Brand,
		&m.Specification, &m.Unit, &m.IndicativePrice, &m.Currency,
		&m.PriceValidityDays, &m.Status, &m.RejectionReason, &m.UnspscCode,
		&m.InternalCategory, &m.ApprovedBy, &m.ApprovedAt, &m.RejectedBy,
		&m.RejectedAt, &m.CreatedAt, &m.UpdatedAt,
	)
	return m, err
}

func (r *repository) GetMaterialByID(ctx context.Context, id uuid.UUID) (CatalogMaterial, error) {
	var m CatalogMaterial
	err := r.db.QueryRow(ctx, `
		SELECT id, vendor_id, category, subcategory, name, brand, specification,
			unit, indicative_price, currency, price_validity_days, status,
			rejection_reason, unspsc_code, internal_category,
			approved_by, approved_at, rejected_by, rejected_at, created_at, updated_at
		FROM catalog_materials WHERE id = $1`, id,
	).Scan(
		&m.ID, &m.VendorID, &m.Category, &m.Subcategory, &m.Name, &m.Brand,
		&m.Specification, &m.Unit, &m.IndicativePrice, &m.Currency,
		&m.PriceValidityDays, &m.Status, &m.RejectionReason, &m.UnspscCode,
		&m.InternalCategory, &m.ApprovedBy, &m.ApprovedAt, &m.RejectedBy,
		&m.RejectedAt, &m.CreatedAt, &m.UpdatedAt,
	)
	return m, err
}

func (r *repository) ListMaterialsByVendor(ctx context.Context, params ListVendorCatalogParams) ([]CatalogMaterial, int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM catalog_materials
		WHERE vendor_id = $1
			AND ($2::text = '' OR status = $2)
			AND ($3::text = '' OR name ILIKE '%' || $3 || '%' OR category ILIKE '%' || $3 || '%' OR specification ILIKE '%' || $3 || '%')`,
		params.VendorID, params.Status, params.Search,
	).Scan(&count)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, vendor_id, category, subcategory, name, brand, specification,
			unit, indicative_price, currency, price_validity_days, status,
			rejection_reason, unspsc_code, internal_category,
			approved_by, approved_at, rejected_by, rejected_at, created_at, updated_at
		FROM catalog_materials
		WHERE vendor_id = $1
			AND ($2::text = '' OR status = $2)
			AND ($3::text = '' OR name ILIKE '%' || $3 || '%' OR category ILIKE '%' || $3 || '%' OR specification ILIKE '%' || $3 || '%')
		ORDER BY updated_at DESC
		LIMIT $4 OFFSET $5`,
		params.VendorID, params.Status, params.Search, params.Limit, params.Offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var materials []CatalogMaterial
	for rows.Next() {
		var m CatalogMaterial
		if err := rows.Scan(
			&m.ID, &m.VendorID, &m.Category, &m.Subcategory, &m.Name, &m.Brand,
			&m.Specification, &m.Unit, &m.IndicativePrice, &m.Currency,
			&m.PriceValidityDays, &m.Status, &m.RejectionReason, &m.UnspscCode,
			&m.InternalCategory, &m.ApprovedBy, &m.ApprovedAt, &m.RejectedBy,
			&m.RejectedAt, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		materials = append(materials, m)
	}

	return materials, count, rows.Err()
}

func (r *repository) ApproveMaterial(ctx context.Context, id uuid.UUID, approverID uuid.UUID, unspscCode pgtype.Text, internalCategory pgtype.Text) error {
	_, err := r.db.Exec(ctx, `
		UPDATE catalog_materials
		SET status = 'approved', approved_by = $2, approved_at = NOW(),
			unspsc_code = $3, internal_category = $4, updated_at = NOW()
		WHERE id = $1`, id, approverID, unspscCode, internalCategory)
	return err
}

func (r *repository) RejectMaterial(ctx context.Context, id uuid.UUID, rejectorID uuid.UUID, reason string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE catalog_materials
		SET status = 'rejected', rejected_by = $2, rejected_at = NOW(),
			rejection_reason = $3, updated_at = NOW()
		WHERE id = $1`, id, rejectorID, reason)
	return err
}

func (r *repository) DeleteMaterial(ctx context.Context, vendorID uuid.UUID, id uuid.UUID) error {
	cmd, err := r.db.Exec(ctx, `DELETE FROM catalog_materials WHERE id = $1 AND vendor_id = $2`, id, vendorID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *repository) CreateService(ctx context.Context, params CreateServiceParams) (CatalogService, error) {
	var s CatalogService
	err := r.db.QueryRow(ctx, `
		INSERT INTO catalog_services (
			vendor_id, category, service_name, scope_description,
			experience_years, manpower_capacity, service_coverage_area,
			certifications, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, vendor_id, category, service_name, scope_description,
			experience_years, manpower_capacity, service_coverage_area,
			certifications, status, rejection_reason, unspsc_code, internal_category,
			approved_by, approved_at, rejected_by, rejected_at, created_at, updated_at`,
		params.VendorID, params.Category, params.ServiceName, params.ScopeDescription,
		params.ExperienceYears, params.ManpowerCapacity, params.ServiceCoverageArea,
		params.Certifications, params.Status,
	).Scan(
		&s.ID, &s.VendorID, &s.Category, &s.ServiceName, &s.ScopeDescription,
		&s.ExperienceYears, &s.ManpowerCapacity, &s.ServiceCoverageArea,
		&s.Certifications, &s.Status, &s.RejectionReason, &s.UnspscCode,
		&s.InternalCategory, &s.ApprovedBy, &s.ApprovedAt, &s.RejectedBy,
		&s.RejectedAt, &s.CreatedAt, &s.UpdatedAt,
	)
	return s, err
}

func (r *repository) GetServiceByID(ctx context.Context, id uuid.UUID) (CatalogService, error) {
	var s CatalogService
	err := r.db.QueryRow(ctx, `
		SELECT id, vendor_id, category, service_name, scope_description,
			experience_years, manpower_capacity, service_coverage_area,
			certifications, status, rejection_reason, unspsc_code, internal_category,
			approved_by, approved_at, rejected_by, rejected_at, created_at, updated_at
		FROM catalog_services WHERE id = $1`, id,
	).Scan(
		&s.ID, &s.VendorID, &s.Category, &s.ServiceName, &s.ScopeDescription,
		&s.ExperienceYears, &s.ManpowerCapacity, &s.ServiceCoverageArea,
		&s.Certifications, &s.Status, &s.RejectionReason, &s.UnspscCode,
		&s.InternalCategory, &s.ApprovedBy, &s.ApprovedAt, &s.RejectedBy,
		&s.RejectedAt, &s.CreatedAt, &s.UpdatedAt,
	)
	return s, err
}

func (r *repository) ListServicesByVendor(ctx context.Context, params ListVendorCatalogParams) ([]CatalogService, int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM catalog_services
		WHERE vendor_id = $1
			AND ($2::text = '' OR status = $2)
			AND ($3::text = '' OR service_name ILIKE '%' || $3 || '%' OR category ILIKE '%' || $3 || '%' OR scope_description ILIKE '%' || $3 || '%')`,
		params.VendorID, params.Status, params.Search,
	).Scan(&count)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, vendor_id, category, service_name, scope_description,
			experience_years, manpower_capacity, service_coverage_area,
			certifications, status, rejection_reason, unspsc_code, internal_category,
			approved_by, approved_at, rejected_by, rejected_at, created_at, updated_at
		FROM catalog_services
		WHERE vendor_id = $1
			AND ($2::text = '' OR status = $2)
			AND ($3::text = '' OR service_name ILIKE '%' || $3 || '%' OR category ILIKE '%' || $3 || '%' OR scope_description ILIKE '%' || $3 || '%')
		ORDER BY updated_at DESC
		LIMIT $4 OFFSET $5`,
		params.VendorID, params.Status, params.Search, params.Limit, params.Offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var services []CatalogService
	for rows.Next() {
		var s CatalogService
		if err := rows.Scan(
			&s.ID, &s.VendorID, &s.Category, &s.ServiceName, &s.ScopeDescription,
			&s.ExperienceYears, &s.ManpowerCapacity, &s.ServiceCoverageArea,
			&s.Certifications, &s.Status, &s.RejectionReason, &s.UnspscCode,
			&s.InternalCategory, &s.ApprovedBy, &s.ApprovedAt, &s.RejectedBy,
			&s.RejectedAt, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		services = append(services, s)
	}

	return services, count, rows.Err()
}

func (r *repository) ApproveService(ctx context.Context, id uuid.UUID, approverID uuid.UUID, unspscCode pgtype.Text, internalCategory pgtype.Text) error {
	_, err := r.db.Exec(ctx, `
		UPDATE catalog_services
		SET status = 'approved', approved_by = $2, approved_at = NOW(),
			unspsc_code = $3, internal_category = $4, updated_at = NOW()
		WHERE id = $1`, id, approverID, unspscCode, internalCategory)
	return err
}

func (r *repository) RejectService(ctx context.Context, id uuid.UUID, rejectorID uuid.UUID, reason string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE catalog_services
		SET status = 'rejected', rejected_by = $2, rejected_at = NOW(),
			rejection_reason = $3, updated_at = NOW()
		WHERE id = $1`, id, rejectorID, reason)
	return err
}

func (r *repository) DeleteService(ctx context.Context, vendorID uuid.UUID, id uuid.UUID) error {
	cmd, err := r.db.Exec(ctx, `DELETE FROM catalog_services WHERE id = $1 AND vendor_id = $2`, id, vendorID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *repository) SearchMaterials(ctx context.Context, params SearchMaterialsParams) ([]MaterialSearchResult, int64, error) {
	// Get count
	var count int64
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM catalog_materials cm
		WHERE cm.status = 'approved'
			AND ($1::text = '' OR cm.category ILIKE '%' || $1 || '%')
			AND ($2::text = '' OR cm.subcategory ILIKE '%' || $2 || '%')
			AND ($3::text = '' OR cm.brand ILIKE '%' || $3 || '%')
			AND ($4::text = '' OR cm.name ILIKE '%' || $4 || '%' OR cm.specification ILIKE '%' || $4 || '%')`,
		params.Category, params.Subcategory, params.Brand, params.Keyword,
	).Scan(&count)
	if err != nil {
		return nil, 0, err
	}

	// Get results
	rows, err := r.db.Query(ctx, `
		SELECT cm.id, cm.vendor_id, v.vendor_name, cm.category, cm.subcategory,
			cm.name, cm.brand, cm.specification, cm.unit, cm.unspsc_code
		FROM catalog_materials cm
		JOIN vendors v ON cm.vendor_id = v.id
		WHERE cm.status = 'approved'
			AND ($1::text = '' OR cm.category ILIKE '%' || $1 || '%')
			AND ($2::text = '' OR cm.subcategory ILIKE '%' || $2 || '%')
			AND ($3::text = '' OR cm.brand ILIKE '%' || $3 || '%')
			AND ($4::text = '' OR cm.name ILIKE '%' || $4 || '%' OR cm.specification ILIKE '%' || $4 || '%')
		ORDER BY cm.name ASC
		LIMIT $5 OFFSET $6`,
		params.Category, params.Subcategory, params.Brand, params.Keyword,
		params.Limit, params.Offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []MaterialSearchResult
	for rows.Next() {
		var m MaterialSearchResult
		if err := rows.Scan(
			&m.ID, &m.VendorID, &m.VendorName, &m.Category, &m.Subcategory,
			&m.Name, &m.Brand, &m.Specification, &m.Unit, &m.UnspscCode,
		); err != nil {
			return nil, 0, err
		}
		results = append(results, m)
	}

	return results, count, rows.Err()
}

func (r *repository) ListCatalogItems(ctx context.Context, params ListCatalogParams) ([]CatalogItemRecord, int64, error) {
	base := `
		WITH catalog_items AS (
			SELECT cm.id, cm.vendor_id, v.vendor_name, 'material'::text AS item_type,
				cm.category, cm.subcategory, cm.name, cm.brand, cm.specification,
				cm.unit::text AS unit, cm.indicative_price, cm.currency,
				cm.price_validity_days, NULL::text AS scope_description,
				NULL::int AS experience_years, NULL::int AS manpower_capacity,
				NULL::text AS service_coverage_area, NULL::text AS certifications,
				cm.status, cm.rejection_reason, cm.unspsc_code, cm.internal_category,
				cm.approved_by, cm.approved_at, cm.created_at, cm.updated_at
			FROM catalog_materials cm
			JOIN vendors v ON v.id = cm.vendor_id
			UNION ALL
			SELECT cs.id, cs.vendor_id, v.vendor_name, 'service'::text AS item_type,
				cs.category, NULL::text AS subcategory, cs.service_name AS name,
				NULL::text AS brand, cs.scope_description AS specification,
				NULL::text AS unit, NULL::numeric AS indicative_price, NULL::text AS currency,
				NULL::int AS price_validity_days, cs.scope_description,
				cs.experience_years, cs.manpower_capacity, cs.service_coverage_area,
				cs.certifications, cs.status, cs.rejection_reason, cs.unspsc_code,
				cs.internal_category, cs.approved_by, cs.approved_at, cs.created_at, cs.updated_at
			FROM catalog_services cs
			JOIN vendors v ON v.id = cs.vendor_id
		)`

	where := `
		FROM catalog_items
		WHERE ($1::text = '' OR status = $1)
			AND ($2::text = '' OR item_type = $2)
			AND ($3::uuid IS NULL OR vendor_id = $3)
			AND ($4::text = '' OR name ILIKE '%' || $4 || '%' OR category ILIKE '%' || $4 || '%' OR specification ILIKE '%' || $4 || '%')`

	var count int64
	if err := r.db.QueryRow(ctx, base+` SELECT COUNT(*) `+where,
		params.Status, params.ItemType, params.VendorID, params.Search,
	).Scan(&count); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, base+`
		SELECT id, vendor_id, vendor_name, item_type, category, subcategory, name,
			brand, specification, unit, indicative_price, currency, price_validity_days,
			scope_description, experience_years, manpower_capacity, service_coverage_area,
			certifications, status, rejection_reason, unspsc_code, internal_category,
			approved_by, approved_at, created_at, updated_at `+where+`
		ORDER BY updated_at DESC
		LIMIT $5 OFFSET $6`,
		params.Status, params.ItemType, params.VendorID, params.Search, params.Limit, params.Offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []CatalogItemRecord
	for rows.Next() {
		var item CatalogItemRecord
		if err := rows.Scan(
			&item.ID, &item.VendorID, &item.VendorName, &item.ItemType, &item.Category,
			&item.Subcategory, &item.Name, &item.Brand, &item.Specification, &item.Unit,
			&item.IndicativePrice, &item.Currency, &item.PriceValidityDays, &item.ScopeDescription,
			&item.ExperienceYears, &item.ManpowerCapacity, &item.CoverageArea, &item.Certifications,
			&item.Status, &item.RejectionReason, &item.UnspscCode, &item.InternalCategory,
			&item.ApprovedBy, &item.ApprovedAt, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, count, rows.Err()
}

func (r *repository) GetCatalogItem(ctx context.Context, id uuid.UUID) (CatalogItemRecord, error) {
	query := `
		WITH catalog_items AS (
			SELECT cm.id, cm.vendor_id, v.vendor_name, 'material'::text AS item_type,
				cm.category, cm.subcategory, cm.name, cm.brand, cm.specification,
				cm.unit::text AS unit, cm.indicative_price, cm.currency,
				cm.price_validity_days, NULL::text AS scope_description,
				NULL::int AS experience_years, NULL::int AS manpower_capacity,
				NULL::text AS service_coverage_area, NULL::text AS certifications,
				cm.status, cm.rejection_reason, cm.unspsc_code, cm.internal_category,
				cm.approved_by, cm.approved_at, cm.created_at, cm.updated_at
			FROM catalog_materials cm
			JOIN vendors v ON v.id = cm.vendor_id
			UNION ALL
			SELECT cs.id, cs.vendor_id, v.vendor_name, 'service'::text AS item_type,
				cs.category, NULL::text AS subcategory, cs.service_name AS name,
				NULL::text AS brand, cs.scope_description AS specification,
				NULL::text AS unit, NULL::numeric AS indicative_price, NULL::text AS currency,
				NULL::int AS price_validity_days, cs.scope_description,
				cs.experience_years, cs.manpower_capacity, cs.service_coverage_area,
				cs.certifications, cs.status, cs.rejection_reason, cs.unspsc_code,
				cs.internal_category, cs.approved_by, cs.approved_at, cs.created_at, cs.updated_at
			FROM catalog_services cs
			JOIN vendors v ON v.id = cs.vendor_id
		)
		SELECT id, vendor_id, vendor_name, item_type, category, subcategory, name,
			brand, specification, unit, indicative_price, currency, price_validity_days,
			scope_description, experience_years, manpower_capacity, service_coverage_area,
			certifications, status, rejection_reason, unspsc_code, internal_category,
			approved_by, approved_at, created_at, updated_at
		FROM catalog_items
		WHERE id = $1`

	var item CatalogItemRecord
	err := r.db.QueryRow(ctx, query, id).Scan(
		&item.ID, &item.VendorID, &item.VendorName, &item.ItemType, &item.Category,
		&item.Subcategory, &item.Name, &item.Brand, &item.Specification, &item.Unit,
		&item.IndicativePrice, &item.Currency, &item.PriceValidityDays, &item.ScopeDescription,
		&item.ExperienceYears, &item.ManpowerCapacity, &item.CoverageArea, &item.Certifications,
		&item.Status, &item.RejectionReason, &item.UnspscCode, &item.InternalCategory,
		&item.ApprovedBy, &item.ApprovedAt, &item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

func (r *repository) SearchServices(ctx context.Context, params SearchServicesParams) ([]ServiceSearchResult, int64, error) {
	// Get count
	var count int64
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM catalog_services cs
		WHERE cs.status = 'approved'
			AND ($1::text = '' OR cs.category ILIKE '%' || $1 || '%')
			AND ($2::text = '' OR cs.service_name ILIKE '%' || $2 || '%' OR cs.scope_description ILIKE '%' || $2 || '%')`,
		params.Category, params.Keyword,
	).Scan(&count)
	if err != nil {
		return nil, 0, err
	}

	// Get results
	rows, err := r.db.Query(ctx, `
		SELECT cs.id, cs.vendor_id, v.vendor_name, cs.category, cs.service_name,
			cs.scope_description, cs.unspsc_code
		FROM catalog_services cs
		JOIN vendors v ON cs.vendor_id = v.id
		WHERE cs.status = 'approved'
			AND ($1::text = '' OR cs.category ILIKE '%' || $1 || '%')
			AND ($2::text = '' OR cs.service_name ILIKE '%' || $2 || '%' OR cs.scope_description ILIKE '%' || $2 || '%')
		ORDER BY cs.service_name ASC
		LIMIT $3 OFFSET $4`,
		params.Category, params.Keyword, params.Limit, params.Offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []ServiceSearchResult
	for rows.Next() {
		var s ServiceSearchResult
		if err := rows.Scan(
			&s.ID, &s.VendorID, &s.VendorName, &s.Category, &s.ServiceName,
			&s.ScopeDescription, &s.UnspscCode,
		); err != nil {
			return nil, 0, err
		}
		results = append(results, s)
	}

	return results, count, rows.Err()
}
