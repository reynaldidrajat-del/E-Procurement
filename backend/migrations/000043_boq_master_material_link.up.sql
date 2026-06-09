-- Link BOQ lines to master materials while preserving BOQ snapshot fields.

ALTER TABLE boq_lines
    ADD COLUMN IF NOT EXISTS master_material_id UUID REFERENCES master_materials(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_boq_lines_master_material ON boq_lines(master_material_id);
