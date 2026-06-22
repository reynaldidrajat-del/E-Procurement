DROP INDEX IF EXISTS idx_master_materials_price_basis;
DROP INDEX IF EXISTS idx_master_materials_reference_price;

ALTER TABLE master_materials
    DROP COLUMN IF EXISTS price_updated_at,
    DROP COLUMN IF EXISTS price_basis,
    DROP COLUMN IF EXISTS currency,
    DROP COLUMN IF EXISTS reference_price;
