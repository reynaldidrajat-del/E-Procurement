-- Catalog queries
-- Requirements: 4.1-4.9

-- name: CreateCatalogMaterial :one
INSERT INTO catalog_materials (
    vendor_id, category, subcategory, name, brand, specification,
    unit, indicative_price, currency, price_validity_days, status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
) RETURNING *;

-- name: GetCatalogMaterialByID :one
SELECT * FROM catalog_materials WHERE id = $1;

-- name: ListCatalogMaterialsByVendor :many
SELECT * FROM catalog_materials
WHERE vendor_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateCatalogMaterialStatus :exec
UPDATE catalog_materials
SET status = $2, updated_at = NOW()
WHERE id = $1;

-- name: ApproveCatalogMaterial :exec
UPDATE catalog_materials
SET status = 'approved',
    approved_by = $2,
    approved_at = NOW(),
    unspsc_code = $3,
    internal_category = $4,
    updated_at = NOW()
WHERE id = $1;

-- name: RejectCatalogMaterial :exec
UPDATE catalog_materials
SET status = 'rejected',
    rejected_by = $2,
    rejected_at = NOW(),
    rejection_reason = $3,
    updated_at = NOW()
WHERE id = $1;

-- name: ResetCatalogMaterialForResubmit :exec
UPDATE catalog_materials
SET status = 'draft',
    rejection_reason = NULL,
    rejected_by = NULL,
    rejected_at = NULL,
    updated_at = NOW()
WHERE id = $1;

-- name: CreateCatalogService :one
INSERT INTO catalog_services (
    vendor_id, category, service_name, scope_description,
    experience_years, manpower_capacity, service_coverage_area,
    certifications, status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
) RETURNING *;

-- name: GetCatalogServiceByID :one
SELECT * FROM catalog_services WHERE id = $1;

-- name: ListCatalogServicesByVendor :many
SELECT * FROM catalog_services
WHERE vendor_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateCatalogServiceStatus :exec
UPDATE catalog_services
SET status = $2, updated_at = NOW()
WHERE id = $1;

-- name: ApproveCatalogService :exec
UPDATE catalog_services
SET status = 'approved',
    approved_by = $2,
    approved_at = NOW(),
    unspsc_code = $3,
    internal_category = $4,
    updated_at = NOW()
WHERE id = $1;

-- name: RejectCatalogService :exec
UPDATE catalog_services
SET status = 'rejected',
    rejected_by = $2,
    rejected_at = NOW(),
    rejection_reason = $3,
    updated_at = NOW()
WHERE id = $1;

-- name: SearchCatalogMaterials :many
SELECT cm.*, v.vendor_name, v.id as search_vendor_id
FROM catalog_materials cm
JOIN vendors v ON cm.vendor_id = v.id
WHERE cm.status = 'approved'
    AND ($1::text = '' OR cm.category ILIKE '%' || $1 || '%')
    AND ($2::text = '' OR cm.subcategory ILIKE '%' || $2 || '%')
    AND ($3::text = '' OR cm.brand ILIKE '%' || $3 || '%')
    AND ($4::text = '' OR cm.name ILIKE '%' || $4 || '%' OR cm.specification ILIKE '%' || $4 || '%')
ORDER BY cm.name ASC
LIMIT $5 OFFSET $6;

-- name: CountSearchCatalogMaterials :one
SELECT COUNT(*)
FROM catalog_materials cm
WHERE cm.status = 'approved'
    AND ($1::text = '' OR cm.category ILIKE '%' || $1 || '%')
    AND ($2::text = '' OR cm.subcategory ILIKE '%' || $2 || '%')
    AND ($3::text = '' OR cm.brand ILIKE '%' || $3 || '%')
    AND ($4::text = '' OR cm.name ILIKE '%' || $4 || '%' OR cm.specification ILIKE '%' || $4 || '%');

-- name: SearchCatalogServices :many
SELECT cs.*, v.vendor_name, v.id as search_vendor_id
FROM catalog_services cs
JOIN vendors v ON cs.vendor_id = v.id
WHERE cs.status = 'approved'
    AND ($1::text = '' OR cs.category ILIKE '%' || $1 || '%')
    AND ($2::text = '' OR cs.service_name ILIKE '%' || $2 || '%' OR cs.scope_description ILIKE '%' || $2 || '%')
ORDER BY cs.service_name ASC
LIMIT $3 OFFSET $4;

-- name: CountSearchCatalogServices :one
SELECT COUNT(*)
FROM catalog_services cs
WHERE cs.status = 'approved'
    AND ($1::text = '' OR cs.category ILIKE '%' || $1 || '%')
    AND ($2::text = '' OR cs.service_name ILIKE '%' || $2 || '%' OR cs.scope_description ILIKE '%' || $2 || '%');
