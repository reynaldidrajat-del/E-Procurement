-- Add commercial reference pricing to master materials.
-- This is an internal estimate/control value, not a committed supplier or PO price.

ALTER TABLE master_materials
    ADD COLUMN IF NOT EXISTS reference_price NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (reference_price >= 0),
    ADD COLUMN IF NOT EXISTS currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    ADD COLUMN IF NOT EXISTS price_basis VARCHAR(50) NOT NULL DEFAULT 'estimate'
        CHECK (price_basis IN ('estimate', 'last_purchase', 'vendor_catalog', 'budgetary_quote', 'contract')),
    ADD COLUMN IF NOT EXISTS price_updated_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_master_materials_reference_price ON master_materials(reference_price);
CREATE INDEX IF NOT EXISTS idx_master_materials_price_basis ON master_materials(price_basis);

-- Initial internal estimates for seeded property master materials.
-- These values are used for BOQ estimating convenience and do not replace RFQ/PO/contract pricing.
WITH reference_prices AS (
    SELECT
        id,
        CASE
            WHEN material_code = 'MAT-STR-004' THEN 67000
            WHEN material_code = 'MAT-ARC-003' THEN 73000
            WHEN material_code = 'MAT-ARC-004' THEN 78000
            WHEN material_code = 'MAT-MEP-014' THEN 96000
            WHEN material_code IN ('MAT-MEP-001', 'MAT-MEP-002') THEN 54000
            WHEN material_code IN ('MAT-STR-007', 'MAT-STR-008', 'MAT-STR-009', 'MAT-STR-010', 'MAT-STR-023', 'MAT-STR-024') THEN 15500
            WHEN material_code = 'MAT-STR-011' THEN 325000
            WHEN material_code = 'MAT-STR-012' THEN 22000
            WHEN material_code = 'MAT-STR-016' THEN 24500
            WHEN material_code = 'MAT-EQP-001' THEN 850000000
            WHEN material_code = 'MAT-EQP-002' THEN 1250000000
            WHEN material_code = 'MAT-EQP-005' THEN 950000000
            WHEN material_code = 'MAT-EQP-006' THEN 650000000
            WHEN material_code = 'MAT-EQP-008' THEN 1100000000
            WHEN material_code = 'MAT-EQP-012' THEN 1800000000
            WHEN material_code = 'MAT-MEP-034' THEN 3200000000
            WHEN material_code = 'MAT-MEP-035' THEN 850000000
            WHEN material_code = 'MAT-MEP-040' THEN 1450000000
            WHEN material_code = 'MAT-MEP-041' THEN 950000000
            WHEN material_name ILIKE '%ready-mix concrete%' THEN
                CASE
                    WHEN material_name ILIKE '%K-350%' THEN 1180000
                    WHEN material_name ILIKE '%K-300%' THEN 1080000
                    ELSE 980000
                END
            WHEN material_name ILIKE '%cement%' AND unit = 'bag' THEN 67000
            WHEN material_name ILIKE '%mortar%' AND unit = 'bag' THEN 73000
            WHEN material_name ILIKE '%rebar%' OR subcategory = 'Reinforcement' THEN
                CASE
                    WHEN unit = 'pcs' THEN 95000
                    WHEN unit = 'sheet' THEN 325000
                    ELSE 15500
                END
            WHEN category = 'Architecture' THEN
                CASE
                    WHEN subcategory = 'Masonry' AND unit = 'm3' THEN 850000
                    WHEN subcategory = 'Masonry' AND unit = 'pcs' THEN 1350
                    WHEN subcategory = 'Waterproofing' AND unit = 'pail' THEN 425000
                    WHEN subcategory = 'Waterproofing' AND unit = 'm2' THEN 115000
                    WHEN subcategory = 'Waterproofing' AND unit = 'm' THEN 85000
                    WHEN subcategory = 'Roofing' THEN 195000
                    WHEN subcategory = 'Facade' THEN 1450000
                    WHEN subcategory = 'Glass' THEN 875000
                    WHEN subcategory = 'Door and window' AND unit = 'set' THEN 3250000
                    WHEN subcategory = 'Door and window' THEN 950000
                    WHEN subcategory = 'Door hardware' THEN 425000
                    WHEN subcategory = 'Railing' THEN 1350000
                    ELSE 250000
                END
            WHEN category = 'Finishes' THEN
                CASE
                    WHEN subcategory = 'Flooring' AND material_name ILIKE '%natural stone%' THEN 950000
                    WHEN subcategory = 'Flooring' THEN 185000
                    WHEN subcategory = 'Wall finish' AND unit = 'sheet' THEN 115000
                    WHEN subcategory = 'Wall finish' THEN 165000
                    WHEN subcategory = 'Ceiling' AND unit = 'pcs' THEN 250000
                    WHEN subcategory = 'Ceiling' THEN 145000
                    WHEN subcategory = 'Paint' THEN 425000
                    WHEN subcategory = 'Sealant' AND unit = 'tube' THEN 65000
                    WHEN subcategory = 'Sealant' THEN 375000
                    ELSE 150000
                END
            WHEN category = 'MEP' THEN
                CASE
                    WHEN subcategory = 'Plumbing' AND unit = 'unit' THEN 18000000
                    WHEN subcategory = 'Plumbing' AND unit IN ('pcs', 'set') THEN 1250000
                    WHEN subcategory = 'Plumbing' THEN 65000
                    WHEN subcategory = 'Sanitary' THEN 1850000
                    WHEN subcategory = 'Fire protection' AND unit = 'set' THEN 450000000
                    WHEN subcategory = 'Fire protection' AND unit = 'unit' THEN 18500000
                    WHEN subcategory = 'Fire protection' THEN 285000
                    WHEN subcategory = 'HVAC' AND unit = 'unit' THEN 65000000
                    WHEN subcategory = 'HVAC' THEN 225000
                    WHEN subcategory = 'Electrical' AND unit = 'unit' THEN 145000000
                    WHEN subcategory = 'Electrical' AND unit = 'set' THEN 850000
                    WHEN subcategory = 'Electrical' THEN 125000
                    WHEN subcategory = 'ELV' AND unit IN ('unit', 'set') THEN 3500000
                    WHEN subcategory = 'ELV' THEN 45000
                    ELSE 250000
                END
            WHEN category = 'Sitework' THEN
                CASE
                    WHEN subcategory = 'Earthwork' THEN 185000
                    WHEN subcategory = 'Drainage' THEN 650000
                    WHEN subcategory = 'Survey and setting out' THEN 350000
                    ELSE 125000
                END
            WHEN category = 'Structure' THEN
                CASE
                    WHEN subcategory = 'Concrete' THEN 950000
                    WHEN subcategory = 'Aggregate' THEN 285000
                    WHEN subcategory = 'Formwork' AND unit = 'm3' THEN 4500000
                    WHEN subcategory = 'Formwork' THEN 285000
                    WHEN subcategory = 'Steel' THEN 24500
                    WHEN subcategory = 'Repair' AND unit = 'bag' THEN 185000
                    WHEN subcategory = 'Piling' AND unit = 'm' THEN 425000
                    WHEN subcategory = 'Piling' THEN 1150000
                    WHEN subcategory = 'Concrete admixture' THEN 45000
                    WHEN subcategory = 'Post tensioning' AND unit = 'kg' THEN 32000
                    WHEN subcategory = 'Post tensioning' THEN 275000
                    WHEN subcategory = 'Precast' THEN 750000
                    ELSE 250000
                END
            WHEN category = 'External Works' THEN
                CASE
                    WHEN subcategory = 'Roadwork' AND unit = 'ton' THEN 1250000
                    WHEN subcategory = 'Roadwork' THEN 375000
                    WHEN subcategory = 'Paving' THEN 145000
                    WHEN subcategory = 'Drainage' THEN 850000
                    WHEN subcategory = 'Landscape' AND unit = 'unit' THEN 1250000
                    WHEN subcategory = 'Landscape' THEN 125000
                    WHEN subcategory = 'Fence and gate' AND unit = 'set' THEN 95000000
                    WHEN subcategory = 'Fence and gate' THEN 650000
                    ELSE 275000
                END
            WHEN category = 'Temporary Works' THEN
                CASE
                    WHEN subcategory = 'Site facilities' AND unit = 'unit' THEN 35000000
                    WHEN subcategory = 'Site facilities' THEN 185000
                    WHEN subcategory = 'HSE' AND unit = 'set' THEN 850000
                    WHEN subcategory = 'HSE' THEN 45000
                    WHEN subcategory = 'Logistics' AND unit = 'unit' THEN 125000000
                    WHEN subcategory = 'Logistics' THEN 75000
                    WHEN subcategory = 'Consumables' THEN 65000
                    ELSE 100000
                END
            WHEN category = 'Equipment' THEN
                CASE
                    WHEN subcategory = 'Vertical transport' THEN 850000000
                    WHEN subcategory = 'Mechanical' THEN 125000000
                    WHEN subcategory = 'Electrical' THEN 750000000
                    WHEN subcategory = 'Waste management' THEN 350000000
                    ELSE 100000000
                END
            WHEN category = 'FF&E' THEN
                CASE
                    WHEN unit = 'lot' THEN 750000000
                    WHEN subcategory = 'Furniture' THEN 35000000
                    WHEN subcategory = 'Appliance' AND unit = 'set' THEN 8500000
                    WHEN subcategory = 'Appliance' THEN 4500000
                    WHEN subcategory = 'Signage' THEN 12500000
                    WHEN subcategory = 'Window treatment' THEN 285000
                    ELSE 5000000
                END
            WHEN category = 'Operations' THEN
                CASE
                    WHEN unit = 'pail' THEN 650000
                    WHEN unit = 'kg' THEN 225000
                    WHEN unit = 'ltr' THEN 45000
                    WHEN unit = 'set' THEN 750000
                    ELSE 250000
                END
            ELSE
                CASE
                    WHEN unit = 'kg' THEN 25000
                    WHEN unit = 'm3' THEN 350000
                    WHEN unit = 'm2' THEN 185000
                    WHEN unit = 'm' THEN 85000
                    WHEN unit = 'pcs' THEN 75000
                    WHEN unit = 'set' THEN 500000
                    WHEN unit = 'unit' THEN 2500000
                    WHEN unit = 'bag' THEN 75000
                    WHEN unit = 'sheet' THEN 185000
                    WHEN unit = 'pail' THEN 450000
                    WHEN unit = 'tube' THEN 65000
                    WHEN unit = 'ltr' THEN 45000
                    WHEN unit = 'point' THEN 350000
                    WHEN unit = 'ton' THEN 1250000
                    WHEN unit = 'lot' THEN 500000000
                    WHEN unit = 'roll' THEN 85000
                    ELSE 100000
                END
        END AS reference_price
    FROM master_materials
)
UPDATE master_materials AS material
SET
    reference_price = reference_prices.reference_price,
    currency = 'IDR',
    price_basis = 'estimate',
    price_updated_at = COALESCE(material.price_updated_at, NOW()),
    updated_at = NOW()
FROM reference_prices
WHERE material.id = reference_prices.id
    AND material.reference_price = 0
    AND reference_prices.reference_price > 0;
