package mastermaterials

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type materialRecord struct {
	ID                      uuid.UUID
	MaterialCode            string
	Category                string
	Subcategory             string
	MaterialName            string
	Specification           string
	Unit                    string
	ReferencePrice          float64
	Currency                string
	PriceBasis              string
	PriceUpdatedAt          *time.Time
	DefaultProcurementRoute string
	LeadTimeDays            int32
	Criticality             string
	IsActive                bool
	Notes                   string
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

type createParams struct {
	MaterialCode            string
	Category                string
	Subcategory             string
	MaterialName            string
	Specification           string
	Unit                    string
	ReferencePrice          float64
	Currency                string
	PriceBasis              string
	DefaultProcurementRoute string
	LeadTimeDays            int32
	Criticality             string
	IsActive                bool
	Notes                   string
}

type updateParams struct {
	Category                string
	Subcategory             string
	MaterialName            string
	Specification           string
	Unit                    string
	ReferencePrice          float64
	Currency                string
	PriceBasis              string
	DefaultProcurementRoute string
	LeadTimeDays            int32
	Criticality             string
	IsActive                bool
	Notes                   string
}

type Repository interface {
	ListMaterials(ctx context.Context, input ListInput) ([]materialRecord, int64, error)
	CreateMaterial(ctx context.Context, input createParams) (materialRecord, error)
	UpdateMaterial(ctx context.Context, id uuid.UUID, input updateParams) (materialRecord, error)
	GetStats(ctx context.Context) (*StatsResponse, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) ListMaterials(ctx context.Context, input ListInput) ([]materialRecord, int64, error) {
	offset := (input.Page - 1) * input.PerPage
	searchTerms, aliasSearchTerms := normalizedInputSearchTerms(input)

	total, err := r.countMaterials(ctx, input)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			material_code,
			category,
			subcategory,
			material_name,
			specification,
			unit,
			reference_price,
			currency,
			price_basis,
			price_updated_at,
			default_procurement_route,
			lead_time_days,
			criticality,
			is_active,
			notes,
			created_at,
			updated_at
		FROM master_materials
		WHERE (
				cardinality($1::text[]) = 0
				AND cardinality($2::text[]) = 0
				OR EXISTS (
					SELECT 1
					FROM unnest($1::text[]) AS search_terms(term)
					WHERE material_code ILIKE '%' || search_terms.term || '%'
						OR category ILIKE '%' || search_terms.term || '%'
						OR subcategory ILIKE '%' || search_terms.term || '%'
						OR material_name ILIKE '%' || search_terms.term || '%'
						OR specification ILIKE '%' || search_terms.term || '%'
				)
				OR EXISTS (
					SELECT 1
					FROM unnest($2::text[]) AS alias_terms(term)
					WHERE (
						material_code || ' ' ||
						category || ' ' ||
						subcategory || ' ' ||
						material_name || ' ' ||
						specification
					) ~* ('(^|[^[:alnum:]])' || alias_terms.term || '([^[:alnum:]]|$)')
				)
			)
			AND ($3 = '' OR category = $3)
			AND ($4 = '' OR subcategory = $4)
			AND (
				$5 = ''
				OR ($5 = 'active' AND is_active = true)
				OR ($5 = 'inactive' AND is_active = false)
			)
		ORDER BY category, subcategory, material_name
		LIMIT $6 OFFSET $7
	`, searchTerms, aliasSearchTerms, input.Category, input.Subcategory, input.Active, input.PerPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	materials := make([]materialRecord, 0)
	for rows.Next() {
		record, err := scanMaterial(rows)
		if err != nil {
			return nil, 0, err
		}
		materials = append(materials, record)
	}

	return materials, total, rows.Err()
}

func (r *repository) CreateMaterial(ctx context.Context, input createParams) (materialRecord, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO master_materials (
			material_code,
			category,
			subcategory,
			material_name,
			specification,
			unit,
			reference_price,
			currency,
			price_basis,
			price_updated_at,
			default_procurement_route,
			lead_time_days,
			criticality,
			is_active,
			notes
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CASE WHEN $7 > 0 THEN NOW() ELSE NULL END, $10, $11, $12, $13, $14)
		RETURNING
			id,
			material_code,
			category,
			subcategory,
			material_name,
			specification,
			unit,
			reference_price,
			currency,
			price_basis,
			price_updated_at,
			default_procurement_route,
			lead_time_days,
			criticality,
			is_active,
			notes,
			created_at,
			updated_at
	`,
		input.MaterialCode,
		input.Category,
		input.Subcategory,
		input.MaterialName,
		input.Specification,
		input.Unit,
		input.ReferencePrice,
		input.Currency,
		input.PriceBasis,
		input.DefaultProcurementRoute,
		input.LeadTimeDays,
		input.Criticality,
		input.IsActive,
		input.Notes,
	)

	record, err := scanMaterial(row)
	if err != nil {
		return materialRecord{}, normalizeWriteError(err)
	}
	return record, nil
}

func (r *repository) UpdateMaterial(ctx context.Context, id uuid.UUID, input updateParams) (materialRecord, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE master_materials
		SET
			category = $2,
			subcategory = $3,
			material_name = $4,
			specification = $5,
			unit = $6,
			reference_price = $7,
			currency = $8,
			price_basis = $9,
			price_updated_at = CASE
				WHEN $7 > 0 AND (
					reference_price IS DISTINCT FROM $7
					OR currency IS DISTINCT FROM $8
					OR price_basis IS DISTINCT FROM $9
				) THEN NOW()
				WHEN $7 = 0 THEN NULL
				ELSE price_updated_at
			END,
			default_procurement_route = $10,
			lead_time_days = $11,
			criticality = $12,
			is_active = $13,
			notes = $14,
			updated_at = NOW()
		WHERE id = $1
		RETURNING
			id,
			material_code,
			category,
			subcategory,
			material_name,
			specification,
			unit,
			reference_price,
			currency,
			price_basis,
			price_updated_at,
			default_procurement_route,
			lead_time_days,
			criticality,
			is_active,
			notes,
			created_at,
			updated_at
	`,
		id,
		input.Category,
		input.Subcategory,
		input.MaterialName,
		input.Specification,
		input.Unit,
		input.ReferencePrice,
		input.Currency,
		input.PriceBasis,
		input.DefaultProcurementRoute,
		input.LeadTimeDays,
		input.Criticality,
		input.IsActive,
		input.Notes,
	)

	record, err := scanMaterial(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return materialRecord{}, ErrMaterialNotFound
		}
		return materialRecord{}, normalizeWriteError(err)
	}
	return record, nil
}

func (r *repository) GetStats(ctx context.Context) (*StatsResponse, error) {
	var stats StatsResponse
	if err := r.db.QueryRow(ctx, `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE is_active = true) AS active,
			COUNT(*) FILTER (WHERE is_active = false) AS inactive,
			COUNT(*) FILTER (WHERE is_active = true AND reference_price > 0) AS priced,
			COUNT(*) FILTER (WHERE is_active = true AND reference_price = 0) AS missing_price
		FROM master_materials
	`).Scan(&stats.Total, &stats.Active, &stats.Inactive, &stats.Priced, &stats.MissingPrice); err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT category, COUNT(*)
		FROM master_materials
		WHERE is_active = true
		GROUP BY category
		ORDER BY COUNT(*) DESC, category
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats.Categories = make([]CategoryCount, 0)
	for rows.Next() {
		var count CategoryCount
		if err := rows.Scan(&count.Category, &count.Count); err != nil {
			return nil, err
		}
		stats.Categories = append(stats.Categories, count)
	}
	return &stats, rows.Err()
}

func (r *repository) countMaterials(ctx context.Context, input ListInput) (int64, error) {
	var total int64
	searchTerms, aliasSearchTerms := normalizedInputSearchTerms(input)
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM master_materials
		WHERE (
				cardinality($1::text[]) = 0
				AND cardinality($2::text[]) = 0
				OR EXISTS (
					SELECT 1
					FROM unnest($1::text[]) AS search_terms(term)
					WHERE material_code ILIKE '%' || search_terms.term || '%'
						OR category ILIKE '%' || search_terms.term || '%'
						OR subcategory ILIKE '%' || search_terms.term || '%'
						OR material_name ILIKE '%' || search_terms.term || '%'
						OR specification ILIKE '%' || search_terms.term || '%'
				)
				OR EXISTS (
					SELECT 1
					FROM unnest($2::text[]) AS alias_terms(term)
					WHERE (
						material_code || ' ' ||
						category || ' ' ||
						subcategory || ' ' ||
						material_name || ' ' ||
						specification
					) ~* ('(^|[^[:alnum:]])' || alias_terms.term || '([^[:alnum:]]|$)')
				)
			)
			AND ($3 = '' OR category = $3)
			AND ($4 = '' OR subcategory = $4)
			AND (
				$5 = ''
				OR ($5 = 'active' AND is_active = true)
				OR ($5 = 'inactive' AND is_active = false)
			)
	`, searchTerms, aliasSearchTerms, input.Category, input.Subcategory, input.Active).Scan(&total)
	return total, err
}

func normalizedInputSearchTerms(input ListInput) ([]string, []string) {
	if input.searchTerms != nil || input.aliasSearchTerms != nil {
		return input.searchTerms, input.aliasSearchTerms
	}
	searchTerms := normalizeSearchTerms(input.Search)
	return searchTerms.broad, searchTerms.aliases
}

func scanMaterial(row pgx.Row) (materialRecord, error) {
	var record materialRecord
	err := row.Scan(
		&record.ID,
		&record.MaterialCode,
		&record.Category,
		&record.Subcategory,
		&record.MaterialName,
		&record.Specification,
		&record.Unit,
		&record.ReferencePrice,
		&record.Currency,
		&record.PriceBasis,
		&record.PriceUpdatedAt,
		&record.DefaultProcurementRoute,
		&record.LeadTimeDays,
		&record.Criticality,
		&record.IsActive,
		&record.Notes,
		&record.CreatedAt,
		&record.UpdatedAt,
	)
	return record, err
}

func normalizeWriteError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMaterialNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" && strings.Contains(pgErr.ConstraintName, "master_materials_material_code") {
			return ErrMaterialCodeExists
		}
	}

	return err
}
