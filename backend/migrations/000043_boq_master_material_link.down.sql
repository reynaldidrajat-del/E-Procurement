DROP INDEX IF EXISTS idx_boq_lines_master_material;

ALTER TABLE boq_lines
    DROP COLUMN IF EXISTS master_material_id;
