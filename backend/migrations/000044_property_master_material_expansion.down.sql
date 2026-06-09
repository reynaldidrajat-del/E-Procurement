DELETE FROM master_materials
WHERE
    (material_code BETWEEN 'MAT-STR-019' AND 'MAT-STR-030')
    OR (material_code BETWEEN 'MAT-ARC-018' AND 'MAT-ARC-030')
    OR (material_code BETWEEN 'MAT-FIN-015' AND 'MAT-FIN-026')
    OR (material_code BETWEEN 'MAT-MEP-025' AND 'MAT-MEP-048')
    OR (material_code BETWEEN 'MAT-EXT-007' AND 'MAT-EXT-018')
    OR (material_code BETWEEN 'MAT-TMP-008' AND 'MAT-TMP-015')
    OR (material_code BETWEEN 'MAT-EQP-008' AND 'MAT-EQP-014')
    OR (material_code BETWEEN 'MAT-FFE-004' AND 'MAT-FFE-012')
    OR (material_code BETWEEN 'MAT-OPS-001' AND 'MAT-OPS-008');
