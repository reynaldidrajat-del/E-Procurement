-- Business seed data for PT Nusa Properti Sejahtera.
-- Scenario: the e-procurement system has been used operationally since January 2025.
-- The script is intentionally idempotent for deterministic seed IDs and natural unique keys.

BEGIN;

-- The base migration only created 2026 audit partitions. Add 2025 partitions so historical
-- operator activity from the requested period can be stored in the same audit model.
DO $$
DECLARE
  month_no int;
  partition_name text;
  start_date date;
  end_date date;
BEGIN
  FOR month_no IN 1..12 LOOP
    partition_name := 'audit_logs_y2025m' || lpad(month_no::text, 2, '0');
    start_date := make_date(2025, month_no, 1);
    end_date := start_date + interval '1 month';
    EXECUTE format(
      'CREATE TABLE IF NOT EXISTS %I PARTITION OF audit_logs FOR VALUES FROM (%L) TO (%L)',
      partition_name,
      start_date,
      end_date
    );
  END LOOP;
END $$;

-- Roles used by the seeded operator workflow.
INSERT INTO roles (name, description, role_type)
VALUES
  ('procurement_staff', 'Procurement Staff', 'internal'),
  ('project_manager', 'Project Manager', 'internal'),
  ('quantity_surveyor', 'Quantity Surveyor', 'internal'),
  ('finance_staff', 'Finance Staff', 'internal'),
  ('technical_evaluator', 'Technical Evaluator', 'internal'),
  ('director', 'Director / Approver', 'internal'),
  ('vendor_admin', 'Vendor Administrator', 'vendor'),
  ('auditor', 'Internal Auditor', 'internal')
ON CONFLICT (name) DO UPDATE SET
  description = EXCLUDED.description,
  role_type = EXCLUDED.role_type;

WITH role_permission_seed(role_name, resource, action) AS (
  VALUES
    ('procurement_staff', 'projects', 'read'),
    ('procurement_staff', 'procurement_plans', 'read'),
    ('procurement_staff', 'procurement_plans', 'create'),
    ('procurement_staff', 'procurement_plans', 'update'),
    ('procurement_staff', 'purchase_requests', 'read'),
    ('procurement_staff', 'purchase_requests', 'update'),
    ('procurement_staff', 'rfqs', 'read'),
    ('procurement_staff', 'rfqs', 'create'),
    ('procurement_staff', 'rfqs', 'update'),
    ('procurement_staff', 'rfqs', 'publish'),
    ('procurement_staff', 'purchase_orders', 'read'),
    ('procurement_staff', 'purchase_orders', 'create'),
    ('procurement_staff', 'purchase_orders', 'update'),
    ('procurement_staff', 'purchase_orders', 'issue'),
    ('procurement_staff', 'vendors', 'read'),
    ('procurement_staff', 'vendors', 'update'),
    ('procurement_staff', 'catalog', 'read'),
    ('procurement_staff', 'catalog', 'approve'),
    ('procurement_staff', 'reports', 'read'),
    ('project_manager', 'projects', 'read'),
    ('project_manager', 'projects', 'update'),
    ('project_manager', 'purchase_requests', 'read'),
    ('project_manager', 'purchase_requests', 'create'),
    ('project_manager', 'purchase_requests', 'approve'),
    ('project_manager', 'approvals', 'read'),
    ('project_manager', 'approvals', 'approve'),
    ('project_manager', 'delivery', 'read'),
    ('project_manager', 'reports', 'read'),
    ('quantity_surveyor', 'projects', 'read'),
    ('quantity_surveyor', 'contracts', 'read'),
    ('quantity_surveyor', 'delivery', 'read'),
    ('quantity_surveyor', 'delivery', 'create'),
    ('quantity_surveyor', 'delivery', 'update'),
    ('quantity_surveyor', 'invoices', 'read'),
    ('quantity_surveyor', 'performance', 'create'),
    ('finance_staff', 'purchase_orders', 'read'),
    ('finance_staff', 'contracts', 'read'),
    ('finance_staff', 'invoices', 'read'),
    ('finance_staff', 'invoices', 'update'),
    ('finance_staff', 'invoices', 'verify'),
    ('finance_staff', 'approvals', 'read'),
    ('finance_staff', 'approvals', 'approve'),
    ('technical_evaluator', 'rfqs', 'read'),
    ('technical_evaluator', 'evaluations', 'read'),
    ('technical_evaluator', 'evaluations', 'create'),
    ('technical_evaluator', 'evaluations', 'update'),
    ('director', 'approvals', 'read'),
    ('director', 'approvals', 'approve'),
    ('director', 'approvals', 'reject'),
    ('director', 'contracts', 'approve'),
    ('director', 'reports', 'read'),
    ('vendor_admin', 'vendors', 'read'),
    ('vendor_admin', 'vendors', 'update'),
    ('vendor_admin', 'catalog', 'read'),
    ('vendor_admin', 'catalog', 'create'),
    ('vendor_admin', 'catalog', 'update'),
    ('vendor_admin', 'purchase_orders', 'read'),
    ('vendor_admin', 'invoices', 'read'),
    ('vendor_admin', 'invoices', 'create'),
    ('auditor', 'audit', 'read'),
    ('auditor', 'reports', 'read'),
    ('auditor', 'vendors', 'read'),
    ('auditor', 'purchase_orders', 'read'),
    ('auditor', 'contracts', 'read'),
    ('auditor', 'invoices', 'read')
)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM role_permission_seed seed
JOIN roles r ON r.name = seed.role_name
JOIN permissions p ON p.resource = seed.resource AND p.action = seed.action
ON CONFLICT DO NOTHING;

WITH admin_password AS (
  SELECT COALESCE(
    (SELECT password_hash FROM users WHERE email = 'admin' LIMIT 1),
    (SELECT password_hash FROM users WHERE email = 'superadmin@eprocurement.local' LIMIT 1)
  ) AS password_hash
),
seed_users(id, email, first_name, last_name, user_type, status, created_at) AS (
  VALUES
    ('20250000-0000-0000-0001-000000000001'::uuid, 'maya.procurement@nusaproperti.co.id', 'Maya', 'Prameswari', 'internal', 'active', '2025-01-03 08:10:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000002'::uuid, 'rizky.procurement@nusaproperti.co.id', 'Rizky', 'Fauzan', 'internal', 'active', '2025-01-03 08:12:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000003'::uuid, 'nadia.pm@nusaproperti.co.id', 'Nadia', 'Salsabila', 'internal', 'active', '2025-01-03 08:15:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000004'::uuid, 'dian.qs@nusaproperti.co.id', 'Dian', 'Permata', 'internal', 'active', '2025-01-03 08:17:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000005'::uuid, 'hendra.finance@nusaproperti.co.id', 'Hendra', 'Wijaya', 'internal', 'active', '2025-01-03 08:20:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000006'::uuid, 'tara.evaluator@nusaproperti.co.id', 'Tara', 'Kusuma', 'internal', 'active', '2025-01-03 08:25:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000007'::uuid, 'bagus.director@nusaproperti.co.id', 'Bagus', 'Mahendra', 'internal', 'active', '2025-01-03 08:30:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000008'::uuid, 'sari.warehouse@nusaproperti.co.id', 'Sari', 'Handayani', 'internal', 'active', '2025-01-03 08:35:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000009'::uuid, 'lukman.audit@nusaproperti.co.id', 'Lukman', 'Hakim', 'internal', 'active', '2025-01-03 08:40:00+07'::timestamptz)
)
INSERT INTO users (id, email, password_hash, first_name, last_name, user_type, status, created_at, updated_at, last_login_at)
SELECT
  seed.id,
  seed.email,
  admin_password.password_hash,
  seed.first_name,
  seed.last_name,
  seed.user_type,
  seed.status,
  seed.created_at,
  seed.created_at,
  seed.created_at + interval '2 days'
FROM seed_users seed
CROSS JOIN admin_password
ON CONFLICT (email) DO UPDATE SET
  first_name = EXCLUDED.first_name,
  last_name = EXCLUDED.last_name,
  user_type = EXCLUDED.user_type,
  status = EXCLUDED.status,
  updated_at = EXCLUDED.updated_at,
  last_login_at = EXCLUDED.last_login_at;

WITH assignments(email, role_name) AS (
  VALUES
    ('maya.procurement@nusaproperti.co.id', 'procurement_staff'),
    ('rizky.procurement@nusaproperti.co.id', 'procurement_staff'),
    ('nadia.pm@nusaproperti.co.id', 'project_manager'),
    ('dian.qs@nusaproperti.co.id', 'quantity_surveyor'),
    ('hendra.finance@nusaproperti.co.id', 'finance_staff'),
    ('tara.evaluator@nusaproperti.co.id', 'technical_evaluator'),
    ('bagus.director@nusaproperti.co.id', 'director'),
    ('sari.warehouse@nusaproperti.co.id', 'quantity_surveyor'),
    ('lukman.audit@nusaproperti.co.id', 'auditor')
)
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM assignments a
JOIN users u ON u.email = a.email
JOIN roles r ON r.name = a.role_name
ON CONFLICT DO NOTHING;

INSERT INTO vendors (
  id, vendor_name, entity_type, nib, npwp, registered_address, operational_address,
  website, company_email, company_phone, year_established, employee_count,
  service_coverage_area, status, email_verified, cumulative_performance_score,
  risk_score, risk_level, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0002-000000000001', 'PT Beton Prima Readymix', 'PT', '9120104490012', '01.901.445.3-092.000', 'Jl. Raya Narogong KM 18, Bekasi', 'Batching Plant Narogong, Bekasi', 'https://betonprima.example', 'tender@betonprima.co.id', '+62-21-8821001', 2009, 420, 'Jabodetabek, Banten, Jawa Barat', 'preferred', true, 4.63, 18, 'low', '2025-01-07 09:00:00+07', '2026-05-01 10:00:00+07'),
  ('20250000-0000-0000-0002-000000000002', 'PT Baja Nusantara Fabrikasi', 'PT', '9120104490013', '02.771.981.4-054.000', 'Kawasan Industri Jababeka Blok C7, Cikarang', 'Gudang Baja Cikarang', 'https://bajanusantara.example', 'sales@bajanusantara.co.id', '+62-21-8934402', 2011, 260, 'Nasional', 'preferred', true, 4.48, 22, 'low', '2025-01-08 09:10:00+07', '2026-05-01 10:00:00+07'),
  ('20250000-0000-0000-0002-000000000003', 'PT MEP Sinergi Indonesia', 'PT', '9120104490014', '03.112.876.5-031.000', 'Jl. TB Simatupang No. 28, Jakarta Selatan', 'Workshop MEP, Depok', 'https://mepsinergi.example', 'tender@mepsinergi.co.id', '+62-21-7883303', 2007, 610, 'Nasional', 'qualified', true, 4.30, 31, 'medium', '2025-01-10 10:20:00+07', '2026-05-02 11:00:00+07'),
  ('20250000-0000-0000-0002-000000000004', 'PT Liftindo Teknologi Mandiri', 'PT', '9120104490015', '04.551.082.7-018.000', 'Jl. Panjang No. 88, Jakarta Barat', 'Service Center Tangerang', 'https://liftindo.example', 'bid@liftindo.co.id', '+62-21-5324404', 2014, 180, 'Jabodetabek dan kota besar Jawa', 'qualified', true, 4.12, 36, 'medium', '2025-02-03 11:00:00+07', '2026-05-03 09:00:00+07'),
  ('20250000-0000-0000-0002-000000000005', 'PT Sumber Keramik Abadi', 'PT', '9120104490016', '05.331.776.2-012.000', 'Jl. Industri Keramik No. 4, Serang', 'Showroom Alam Sutera', 'https://sumberkeramik.example', 'project@sumberkeramik.co.id', '+62-254-209505', 2013, 140, 'Jawa dan Bali', 'registered', true, 3.92, 42, 'medium', '2025-02-05 13:00:00+07', '2026-05-03 09:20:00+07'),
  ('20250000-0000-0000-0002-000000000006', 'PT Landscape Hijau Lestari', 'PT', '9120104490017', '06.772.109.1-033.000', 'Jl. Kebun Raya No. 19, Bogor', 'Nursery Sentul, Bogor', 'https://hijaulestari.example', 'admin@hijaulestari.co.id', '+62-251-760006', 2012, 220, 'Jabodetabek', 'qualified', true, 4.25, 28, 'medium', '2025-02-06 13:20:00+07', '2026-05-04 10:10:00+07'),
  ('20250000-0000-0000-0002-000000000007', 'PT Surya Panel Energi', 'PT', '9120104490018', '07.223.664.6-044.000', 'Jl. Raya Serpong KM 8, Tangerang Selatan', 'Workshop Serpong', 'https://suryapanel.example', 'proposal@suryapanel.co.id', '+62-21-7588807', 2018, 95, 'Jabodetabek dan Jawa Barat', 'registered', true, 3.75, 47, 'medium', '2025-03-01 09:30:00+07', '2026-05-20 14:30:00+07'),
  ('20250000-0000-0000-0002-000000000008', 'CV Karya Mandiri Interior', 'CV', '8120104490019', '08.981.554.9-021.000', 'Jl. Pahlawan No. 34, Tangerang', 'Workshop Cikupa', 'https://karyamandiriinterior.example', 'owner@karyamandiriinterior.co.id', '+62-21-5961008', 2016, 65, 'Jabodetabek', 'restricted', true, 2.65, 78, 'restricted', '2025-03-04 09:40:00+07', '2026-04-11 10:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  vendor_name = EXCLUDED.vendor_name,
  entity_type = EXCLUDED.entity_type,
  nib = EXCLUDED.nib,
  npwp = EXCLUDED.npwp,
  registered_address = EXCLUDED.registered_address,
  operational_address = EXCLUDED.operational_address,
  website = EXCLUDED.website,
  company_email = EXCLUDED.company_email,
  company_phone = EXCLUDED.company_phone,
  year_established = EXCLUDED.year_established,
  employee_count = EXCLUDED.employee_count,
  service_coverage_area = EXCLUDED.service_coverage_area,
  status = EXCLUDED.status,
  email_verified = EXCLUDED.email_verified,
  cumulative_performance_score = EXCLUDED.cumulative_performance_score,
  risk_score = EXCLUDED.risk_score,
  risk_level = EXCLUDED.risk_level,
  updated_at = EXCLUDED.updated_at;

WITH legacy_vendor_profile(
  vendor_name, entity_type, nib, npwp, registered_address, operational_address,
  website, company_email, company_phone, year_established, employee_count,
  service_coverage_area, status, performance_score, risk_score, risk_level
) AS (
  VALUES
    ('PT Baja Konstruksi Indonesia', 'PT', '9120104490001', '01.234.567.8-012.000', 'Jl. Industri No. 45, Cikarang, Bekasi 17530', 'Gudang Baja Blok B-12, Kawasan Industri Cikarang', 'https://bajakonstruksi.example', 'admin@bajakonstruksi.co.id', '+62-21-8931001', 2008, 310, 'Jabodetabek, Jawa Barat, Banten', 'qualified', 4.41, 24, 'low'),
    ('PT Semen Nusantara', 'PT', '9120104490002', '02.345.678.9-013.000', 'Jl. Raya Cibinong No. 12, Bogor 16911', 'Depo Semen Cibinong dan Sentul', 'https://semennusantara.example', 'admin@semennusantara.co.id', '+62-251-8652002', 2005, 520, 'Jabodetabek, Jawa Barat, Jawa Tengah', 'preferred', 4.56, 19, 'low'),
    ('CV Mitra Elektrik', 'CV', '8120104490003', '03.456.789.0-014.000', 'Jl. Kebon Jeruk No. 88, Jakarta Barat', 'Workshop Panel Kebon Jeruk, Jakarta Barat', 'https://mitraelektrik.example', 'info@mitraelektrik.co.id', '+62-21-5366003', 2015, 74, 'Jabodetabek', 'registered', 3.88, 39, 'medium'),
    ('PT Aluminium Perkasa', 'PT', '9120104490004', '04.567.890.1-015.000', 'Jl. Gatot Subroto Km 5, Tangerang', 'Pabrik Extrusion Pasar Kemis, Tangerang', 'https://alumperkasa.example', 'sales@alumperkasa.co.id', '+62-21-5574004', 2010, 185, 'Jawa, Bali, Sumatera Selatan', 'qualified', 4.18, 33, 'medium'),
    ('PT Pipa Jaya Mandiri', 'PT', '9120104490005', '05.678.901.2-016.000', 'Jl. Raya Serang No. 100, Tangerang', 'Depo Pipa Balaraja, Tangerang', 'https://pipajaya.example', 'info@pipajaya.co.id', '+62-21-5955005', 2012, 132, 'Jabodetabek, Banten, Jawa Barat', 'registered', 3.94, 41, 'medium')
)
UPDATE vendors v
SET
  entity_type = seed.entity_type,
  nib = seed.nib,
  npwp = seed.npwp,
  registered_address = seed.registered_address,
  operational_address = seed.operational_address,
  website = seed.website,
  company_email = seed.company_email,
  company_phone = seed.company_phone,
  year_established = seed.year_established,
  employee_count = seed.employee_count,
  service_coverage_area = seed.service_coverage_area,
  status = seed.status,
  email_verified = true,
  cumulative_performance_score = seed.performance_score,
  risk_score = seed.risk_score,
  risk_level = seed.risk_level,
  updated_at = '2026-05-10 09:00:00+07'
FROM legacy_vendor_profile seed
WHERE v.vendor_name = seed.vendor_name;

WITH admin_password AS (
  SELECT COALESCE(
    (SELECT password_hash FROM users WHERE email = 'admin' LIMIT 1),
    (SELECT password_hash FROM users WHERE email = 'superadmin@eprocurement.local' LIMIT 1)
  ) AS password_hash
),
vendor_users(id, email, first_name, last_name, vendor_id, created_at) AS (
  VALUES
    ('20250000-0000-0000-0001-000000000021'::uuid, 'vendor.admin@betonprima.co.id', 'Arif', 'Budiman', '20250000-0000-0000-0002-000000000001'::uuid, '2025-01-09 10:00:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000022'::uuid, 'vendor.admin@bajanusantara.co.id', 'Rina', 'Puspita', '20250000-0000-0000-0002-000000000002'::uuid, '2025-01-09 10:05:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000023'::uuid, 'vendor.admin@mepsinergi.co.id', 'Agus', 'Setiawan', '20250000-0000-0000-0002-000000000003'::uuid, '2025-01-12 10:10:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000024'::uuid, 'vendor.admin@liftindo.co.id', 'Yosep', 'Gunawan', '20250000-0000-0000-0002-000000000004'::uuid, '2025-02-04 10:00:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000025'::uuid, 'vendor.admin@sumberkeramik.co.id', 'Lilis', 'Ambarwati', '20250000-0000-0000-0002-000000000005'::uuid, '2025-02-06 10:00:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000026'::uuid, 'vendor.admin@hijaulestari.co.id', 'Fajar', 'Nugroho', '20250000-0000-0000-0002-000000000006'::uuid, '2025-02-07 10:00:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000027'::uuid, 'vendor.admin@suryapanel.co.id', 'Melati', 'Putri', '20250000-0000-0000-0002-000000000007'::uuid, '2025-03-03 10:00:00+07'::timestamptz),
    ('20250000-0000-0000-0001-000000000028'::uuid, 'vendor.admin@karyamandiriinterior.co.id', 'Rudi', 'Hartono', '20250000-0000-0000-0002-000000000008'::uuid, '2025-03-05 10:00:00+07'::timestamptz)
)
INSERT INTO users (id, email, password_hash, first_name, last_name, user_type, vendor_id, status, created_at, updated_at, last_login_at)
SELECT id, email, admin_password.password_hash, first_name, last_name, 'vendor', vendor_id, 'active', created_at, created_at, created_at + interval '1 day'
FROM vendor_users
CROSS JOIN admin_password
ON CONFLICT (email) DO UPDATE SET
  first_name = EXCLUDED.first_name,
  last_name = EXCLUDED.last_name,
  user_type = EXCLUDED.user_type,
  vendor_id = EXCLUDED.vendor_id,
  status = EXCLUDED.status,
  updated_at = EXCLUDED.updated_at;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u
CROSS JOIN roles r
WHERE r.name = 'vendor_admin'
  AND u.email IN (
    'vendor.admin@betonprima.co.id',
    'vendor.admin@bajanusantara.co.id',
    'vendor.admin@mepsinergi.co.id',
    'vendor.admin@liftindo.co.id',
    'vendor.admin@sumberkeramik.co.id',
    'vendor.admin@hijaulestari.co.id',
    'vendor.admin@suryapanel.co.id',
    'vendor.admin@karyamandiriinterior.co.id'
  )
ON CONFLICT DO NOTHING;

WITH vendor_contact_seed(id, vendor_id, name, position, email, phone, contact_type, created_at) AS (
  VALUES
    ('20250000-0000-0000-0028-000000000001'::uuid, '20250000-0000-0000-0002-000000000001'::uuid, 'Arif Budiman', 'Key Account Manager', 'arif@betonprima.co.id', '+62-812-1000-001', 'sales', '2025-01-09 10:20:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000002'::uuid, '20250000-0000-0000-0002-000000000001'::uuid, 'Wulan Anggraeni', 'Finance Supervisor', 'finance@betonprima.co.id', '+62-812-1000-002', 'finance', '2025-01-09 10:21:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000003'::uuid, '20250000-0000-0000-0002-000000000002'::uuid, 'Rina Puspita', 'Sales Manager', 'rina@bajanusantara.co.id', '+62-812-2000-001', 'sales', '2025-01-09 10:22:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000004'::uuid, '20250000-0000-0000-0002-000000000003'::uuid, 'Agus Setiawan', 'Tender Manager', 'agus@mepsinergi.co.id', '+62-812-3000-001', 'technical', '2025-01-12 10:20:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000005'::uuid, '20250000-0000-0000-0002-000000000004'::uuid, 'Yosep Gunawan', 'Project Sales', 'yosep@liftindo.co.id', '+62-812-4000-001', 'sales', '2025-02-04 10:20:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000006'::uuid, '20250000-0000-0000-0002-000000000005'::uuid, 'Lilis Ambarwati', 'Project Coordinator', 'lilis@sumberkeramik.co.id', '+62-812-5000-001', 'sales', '2025-02-06 10:20:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000007'::uuid, '20250000-0000-0000-0002-000000000006'::uuid, 'Fajar Nugroho', 'Operations Lead', 'fajar@hijaulestari.co.id', '+62-812-6000-001', 'technical', '2025-02-07 10:20:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000008'::uuid, '20250000-0000-0000-0002-000000000007'::uuid, 'Melati Putri', 'Business Development', 'melati@suryapanel.co.id', '+62-812-7000-001', 'sales', '2025-03-03 10:20:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000009'::uuid, '20250000-0000-0000-0002-000000000008'::uuid, 'Rudi Hartono', 'Owner', 'rudi@karyamandiriinterior.co.id', '+62-812-8000-001', 'legal', '2025-03-05 10:20:00+07'::timestamptz)
)
INSERT INTO vendor_contacts (id, vendor_id, name, position, email, phone, contact_type, created_at)
SELECT id, vendor_id, name, position, email, phone, contact_type, created_at
FROM vendor_contact_seed
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name,
  position = EXCLUDED.position,
  email = EXCLUDED.email,
  phone = EXCLUDED.phone,
  contact_type = EXCLUDED.contact_type;

WITH vendor_bank_seed(id, vendor_id, bank_name, account_number, holder_name, branch, verification_status, verified_by, verified_at, created_at) AS (
  VALUES
    ('20250000-0000-0000-0028-000000000021'::uuid, '20250000-0000-0000-0002-000000000001'::uuid, 'Bank Mandiri', '1220008901001', 'PT Beton Prima Readymix', 'Bekasi Narogong', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2025-01-14 14:00:00+07'::timestamptz, '2025-01-09 10:30:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000022'::uuid, '20250000-0000-0000-0002-000000000002'::uuid, 'BCA', '0338007702002', 'PT Baja Nusantara Fabrikasi', 'Cikarang', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2025-01-15 14:00:00+07'::timestamptz, '2025-01-09 10:31:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000023'::uuid, '20250000-0000-0000-0002-000000000003'::uuid, 'BNI', '0091003303003', 'PT MEP Sinergi Indonesia', 'Jakarta Selatan', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2025-01-17 14:00:00+07'::timestamptz, '2025-01-12 10:30:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000024'::uuid, '20250000-0000-0000-0002-000000000004'::uuid, 'Bank Mandiri', '1220004404004', 'PT Liftindo Teknologi Mandiri', 'Jakarta Barat', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2025-02-10 14:00:00+07'::timestamptz, '2025-02-04 10:30:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000025'::uuid, '20250000-0000-0000-0002-000000000005'::uuid, 'BRI', '0099005505005', 'PT Sumber Keramik Abadi', 'Serang', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2025-02-12 14:00:00+07'::timestamptz, '2025-02-06 10:30:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000026'::uuid, '20250000-0000-0000-0002-000000000006'::uuid, 'BCA', '0338006606006', 'PT Landscape Hijau Lestari', 'Bogor', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2025-02-13 14:00:00+07'::timestamptz, '2025-02-07 10:30:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000027'::uuid, '20250000-0000-0000-0002-000000000007'::uuid, 'CIMB Niaga', '0888007707007', 'PT Surya Panel Energi', 'Serpong', 'pending', null, null, '2025-03-03 10:30:00+07'::timestamptz),
    ('20250000-0000-0000-0028-000000000028'::uuid, '20250000-0000-0000-0002-000000000008'::uuid, 'Bank Mandiri', '1220008808008', 'CV Karya Mandiri Interior', 'Tangerang', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2025-03-10 14:00:00+07'::timestamptz, '2025-03-05 10:30:00+07'::timestamptz)
)
INSERT INTO vendor_bank_accounts (
  id, vendor_id, bank_name, account_number_encrypted, holder_name, currency, branch,
  verification_status, verified_by, verified_at, created_at
)
SELECT id, vendor_id, bank_name, convert_to(account_number, 'UTF8'), holder_name, 'IDR', branch, verification_status, verified_by, verified_at, created_at
FROM vendor_bank_seed
ON CONFLICT (id) DO UPDATE SET
  bank_name = EXCLUDED.bank_name,
  account_number_encrypted = EXCLUDED.account_number_encrypted,
  holder_name = EXCLUDED.holder_name,
  branch = EXCLUDED.branch,
  verification_status = EXCLUDED.verification_status,
  verified_by = EXCLUDED.verified_by,
  verified_at = EXCLUDED.verified_at;

WITH doc_seed(vendor_idx, vendor_id, document_type, original_name, issue_date, expiry_date, created_at) AS (
  VALUES
    (1, '20250000-0000-0000-0002-000000000001'::uuid, 'nib', 'NIB PT Beton Prima Readymix.pdf', '2024-12-01'::date, '2029-12-01'::date, '2025-01-09 11:00:00+07'::timestamptz),
    (1, '20250000-0000-0000-0002-000000000001'::uuid, 'npwp', 'NPWP PT Beton Prima Readymix.pdf', '2024-12-01', null, '2025-01-09 11:01:00+07'),
    (1, '20250000-0000-0000-0002-000000000001'::uuid, 'bank_statement', 'Surat Rekening Bank PT Beton Prima Readymix.pdf', '2025-01-08', null, '2025-01-09 11:02:00+07'),
    (1, '20250000-0000-0000-0002-000000000001'::uuid, 'company_deed', 'Akta Perusahaan PT Beton Prima Readymix.pdf', '2023-05-10', null, '2025-01-09 11:03:00+07'),
    (2, '20250000-0000-0000-0002-000000000002'::uuid, 'nib', 'NIB PT Baja Nusantara Fabrikasi.pdf', '2024-12-05', '2029-12-05', '2025-01-09 11:05:00+07'),
    (2, '20250000-0000-0000-0002-000000000002'::uuid, 'npwp', 'NPWP PT Baja Nusantara Fabrikasi.pdf', '2024-12-05', null, '2025-01-09 11:06:00+07'),
    (2, '20250000-0000-0000-0002-000000000002'::uuid, 'bank_statement', 'Surat Rekening Bank PT Baja Nusantara Fabrikasi.pdf', '2025-01-08', null, '2025-01-09 11:07:00+07'),
    (2, '20250000-0000-0000-0002-000000000002'::uuid, 'iso_certificate', 'ISO 9001 PT Baja Nusantara.pdf', '2024-07-01', '2027-07-01', '2025-01-09 11:08:00+07'),
    (3, '20250000-0000-0000-0002-000000000003'::uuid, 'nib', 'NIB PT MEP Sinergi Indonesia.pdf', '2024-11-10', '2029-11-10', '2025-01-12 11:00:00+07'),
    (3, '20250000-0000-0000-0002-000000000003'::uuid, 'npwp', 'NPWP PT MEP Sinergi Indonesia.pdf', '2024-11-10', null, '2025-01-12 11:01:00+07'),
    (3, '20250000-0000-0000-0002-000000000003'::uuid, 'bank_statement', 'Surat Rekening Bank PT MEP Sinergi Indonesia.pdf', '2025-01-11', null, '2025-01-12 11:02:00+07'),
    (3, '20250000-0000-0000-0002-000000000003'::uuid, 'sbu', 'SBU PT MEP Sinergi Indonesia.pdf', '2024-09-01', '2027-09-01', '2025-01-12 11:03:00+07'),
    (4, '20250000-0000-0000-0002-000000000004'::uuid, 'nib', 'NIB PT Liftindo Teknologi Mandiri.pdf', '2024-10-15', '2029-10-15', '2025-02-04 11:00:00+07'),
    (4, '20250000-0000-0000-0002-000000000004'::uuid, 'npwp', 'NPWP PT Liftindo Teknologi Mandiri.pdf', '2024-10-15', null, '2025-02-04 11:01:00+07'),
    (4, '20250000-0000-0000-0002-000000000004'::uuid, 'bank_statement', 'Surat Rekening Bank PT Liftindo Teknologi Mandiri.pdf', '2025-02-03', null, '2025-02-04 11:02:00+07'),
    (4, '20250000-0000-0000-0002-000000000004'::uuid, 'principal_letter', 'Distributor Authorization Liftindo.pdf', '2025-01-01', '2026-12-31', '2025-02-04 11:03:00+07'),
    (5, '20250000-0000-0000-0002-000000000005'::uuid, 'nib', 'NIB PT Sumber Keramik Abadi.pdf', '2024-12-10', '2029-12-10', '2025-02-06 11:00:00+07'),
    (5, '20250000-0000-0000-0002-000000000005'::uuid, 'npwp', 'NPWP PT Sumber Keramik Abadi.pdf', '2024-12-10', null, '2025-02-06 11:01:00+07'),
    (5, '20250000-0000-0000-0002-000000000005'::uuid, 'bank_statement', 'Surat Rekening Bank PT Sumber Keramik Abadi.pdf', '2025-02-05', null, '2025-02-06 11:02:00+07'),
    (5, '20250000-0000-0000-0002-000000000005'::uuid, 'product_certificate', 'Sertifikat Produk Keramik Abadi 2025.pdf', '2025-01-01', '2025-12-31', '2025-02-06 11:03:00+07'),
    (6, '20250000-0000-0000-0002-000000000006'::uuid, 'nib', 'NIB PT Landscape Hijau Lestari.pdf', '2024-12-22', '2029-12-22', '2025-02-07 11:00:00+07'),
    (6, '20250000-0000-0000-0002-000000000006'::uuid, 'npwp', 'NPWP PT Landscape Hijau Lestari.pdf', '2024-12-22', null, '2025-02-07 11:01:00+07'),
    (6, '20250000-0000-0000-0002-000000000006'::uuid, 'bank_statement', 'Surat Rekening Bank PT Landscape Hijau Lestari.pdf', '2025-02-06', null, '2025-02-07 11:02:00+07'),
    (6, '20250000-0000-0000-0002-000000000006'::uuid, 'hse_certificate', 'HSE Certificate Hijau Lestari.pdf', '2025-01-10', '2026-01-10', '2025-02-07 11:03:00+07'),
    (7, '20250000-0000-0000-0002-000000000007'::uuid, 'nib', 'NIB PT Surya Panel Energi.pdf', '2025-01-05', '2030-01-05', '2025-03-03 11:00:00+07'),
    (7, '20250000-0000-0000-0002-000000000007'::uuid, 'npwp', 'NPWP PT Surya Panel Energi.pdf', '2025-01-05', null, '2025-03-03 11:01:00+07'),
    (7, '20250000-0000-0000-0002-000000000007'::uuid, 'bank_statement', 'Surat Rekening Bank PT Surya Panel Energi.pdf', '2025-03-02', null, '2025-03-03 11:02:00+07'),
    (7, '20250000-0000-0000-0002-000000000007'::uuid, 'product_certificate', 'Sertifikasi Instalasi Surya Panel.pdf', '2024-08-01', '2027-08-01', '2025-03-03 11:03:00+07'),
    (8, '20250000-0000-0000-0002-000000000008'::uuid, 'nib', 'NIB CV Karya Mandiri Interior.pdf', '2024-09-11', '2029-09-11', '2025-03-05 11:00:00+07'),
    (8, '20250000-0000-0000-0002-000000000008'::uuid, 'npwp', 'NPWP CV Karya Mandiri Interior.pdf', '2024-09-11', null, '2025-03-05 11:01:00+07'),
    (8, '20250000-0000-0000-0002-000000000008'::uuid, 'bank_statement', 'Surat Rekening Bank CV Karya Mandiri Interior.pdf', '2025-03-04', null, '2025-03-05 11:02:00+07'),
    (8, '20250000-0000-0000-0002-000000000008'::uuid, 'company_deed', 'Akta CV Karya Mandiri Interior.pdf', '2024-12-01', null, '2025-03-05 11:03:00+07')
),
numbered_docs AS (
  SELECT
    row_number() OVER (ORDER BY vendor_idx, document_type, original_name) AS rn,
    doc_seed.*
  FROM doc_seed
)
INSERT INTO files (id, original_name, stored_name, storage_path, mime_type, size_bytes, checksum, scan_status, uploaded_by, created_at)
SELECT
  ('20250000-0000-0000-0028-' || lpad((100 + rn)::text, 12, '0'))::uuid,
  original_name,
  lower(replace(original_name, ' ', '_')),
  'vendor-documents/2025/' || vendor_idx || '/' || lower(replace(original_name, ' ', '_')),
  'application/pdf',
  180000 + rn * 7311,
  md5(original_name || vendor_id::text),
  'clean',
  '20250000-0000-0000-0001-000000000002'::uuid,
  created_at
FROM numbered_docs
ON CONFLICT (id) DO UPDATE SET
  original_name = EXCLUDED.original_name,
  stored_name = EXCLUDED.stored_name,
  storage_path = EXCLUDED.storage_path,
  mime_type = EXCLUDED.mime_type,
  size_bytes = EXCLUDED.size_bytes,
  checksum = EXCLUDED.checksum,
  scan_status = EXCLUDED.scan_status;

WITH doc_seed(vendor_idx, vendor_id, document_type, original_name, issue_date, expiry_date, created_at) AS (
  VALUES
    (1, '20250000-0000-0000-0002-000000000001'::uuid, 'nib', 'NIB PT Beton Prima Readymix.pdf', '2024-12-01'::date, '2029-12-01'::date, '2025-01-09 11:00:00+07'::timestamptz),
    (1, '20250000-0000-0000-0002-000000000001'::uuid, 'npwp', 'NPWP PT Beton Prima Readymix.pdf', '2024-12-01', null, '2025-01-09 11:01:00+07'),
    (1, '20250000-0000-0000-0002-000000000001'::uuid, 'bank_statement', 'Surat Rekening Bank PT Beton Prima Readymix.pdf', '2025-01-08', null, '2025-01-09 11:02:00+07'),
    (1, '20250000-0000-0000-0002-000000000001'::uuid, 'company_deed', 'Akta Perusahaan PT Beton Prima Readymix.pdf', '2023-05-10', null, '2025-01-09 11:03:00+07'),
    (2, '20250000-0000-0000-0002-000000000002'::uuid, 'nib', 'NIB PT Baja Nusantara Fabrikasi.pdf', '2024-12-05', '2029-12-05', '2025-01-09 11:05:00+07'),
    (2, '20250000-0000-0000-0002-000000000002'::uuid, 'npwp', 'NPWP PT Baja Nusantara Fabrikasi.pdf', '2024-12-05', null, '2025-01-09 11:06:00+07'),
    (2, '20250000-0000-0000-0002-000000000002'::uuid, 'bank_statement', 'Surat Rekening Bank PT Baja Nusantara Fabrikasi.pdf', '2025-01-08', null, '2025-01-09 11:07:00+07'),
    (2, '20250000-0000-0000-0002-000000000002'::uuid, 'iso_certificate', 'ISO 9001 PT Baja Nusantara.pdf', '2024-07-01', '2027-07-01', '2025-01-09 11:08:00+07'),
    (3, '20250000-0000-0000-0002-000000000003'::uuid, 'nib', 'NIB PT MEP Sinergi Indonesia.pdf', '2024-11-10', '2029-11-10', '2025-01-12 11:00:00+07'),
    (3, '20250000-0000-0000-0002-000000000003'::uuid, 'npwp', 'NPWP PT MEP Sinergi Indonesia.pdf', '2024-11-10', null, '2025-01-12 11:01:00+07'),
    (3, '20250000-0000-0000-0002-000000000003'::uuid, 'bank_statement', 'Surat Rekening Bank PT MEP Sinergi Indonesia.pdf', '2025-01-11', null, '2025-01-12 11:02:00+07'),
    (3, '20250000-0000-0000-0002-000000000003'::uuid, 'sbu', 'SBU PT MEP Sinergi Indonesia.pdf', '2024-09-01', '2027-09-01', '2025-01-12 11:03:00+07'),
    (4, '20250000-0000-0000-0002-000000000004'::uuid, 'nib', 'NIB PT Liftindo Teknologi Mandiri.pdf', '2024-10-15', '2029-10-15', '2025-02-04 11:00:00+07'),
    (4, '20250000-0000-0000-0002-000000000004'::uuid, 'npwp', 'NPWP PT Liftindo Teknologi Mandiri.pdf', '2024-10-15', null, '2025-02-04 11:01:00+07'),
    (4, '20250000-0000-0000-0002-000000000004'::uuid, 'bank_statement', 'Surat Rekening Bank PT Liftindo Teknologi Mandiri.pdf', '2025-02-03', null, '2025-02-04 11:02:00+07'),
    (4, '20250000-0000-0000-0002-000000000004'::uuid, 'principal_letter', 'Distributor Authorization Liftindo.pdf', '2025-01-01', '2026-12-31', '2025-02-04 11:03:00+07'),
    (5, '20250000-0000-0000-0002-000000000005'::uuid, 'nib', 'NIB PT Sumber Keramik Abadi.pdf', '2024-12-10', '2029-12-10', '2025-02-06 11:00:00+07'),
    (5, '20250000-0000-0000-0002-000000000005'::uuid, 'npwp', 'NPWP PT Sumber Keramik Abadi.pdf', '2024-12-10', null, '2025-02-06 11:01:00+07'),
    (5, '20250000-0000-0000-0002-000000000005'::uuid, 'bank_statement', 'Surat Rekening Bank PT Sumber Keramik Abadi.pdf', '2025-02-05', null, '2025-02-06 11:02:00+07'),
    (5, '20250000-0000-0000-0002-000000000005'::uuid, 'product_certificate', 'Sertifikat Produk Keramik Abadi 2025.pdf', '2025-01-01', '2025-12-31', '2025-02-06 11:03:00+07'),
    (6, '20250000-0000-0000-0002-000000000006'::uuid, 'nib', 'NIB PT Landscape Hijau Lestari.pdf', '2024-12-22', '2029-12-22', '2025-02-07 11:00:00+07'),
    (6, '20250000-0000-0000-0002-000000000006'::uuid, 'npwp', 'NPWP PT Landscape Hijau Lestari.pdf', '2024-12-22', null, '2025-02-07 11:01:00+07'),
    (6, '20250000-0000-0000-0002-000000000006'::uuid, 'bank_statement', 'Surat Rekening Bank PT Landscape Hijau Lestari.pdf', '2025-02-06', null, '2025-02-07 11:02:00+07'),
    (6, '20250000-0000-0000-0002-000000000006'::uuid, 'hse_certificate', 'HSE Certificate Hijau Lestari.pdf', '2025-01-10', '2026-01-10', '2025-02-07 11:03:00+07'),
    (7, '20250000-0000-0000-0002-000000000007'::uuid, 'nib', 'NIB PT Surya Panel Energi.pdf', '2025-01-05', '2030-01-05', '2025-03-03 11:00:00+07'),
    (7, '20250000-0000-0000-0002-000000000007'::uuid, 'npwp', 'NPWP PT Surya Panel Energi.pdf', '2025-01-05', null, '2025-03-03 11:01:00+07'),
    (7, '20250000-0000-0000-0002-000000000007'::uuid, 'bank_statement', 'Surat Rekening Bank PT Surya Panel Energi.pdf', '2025-03-02', null, '2025-03-03 11:02:00+07'),
    (7, '20250000-0000-0000-0002-000000000007'::uuid, 'product_certificate', 'Sertifikasi Instalasi Surya Panel.pdf', '2024-08-01', '2027-08-01', '2025-03-03 11:03:00+07'),
    (8, '20250000-0000-0000-0002-000000000008'::uuid, 'nib', 'NIB CV Karya Mandiri Interior.pdf', '2024-09-11', '2029-09-11', '2025-03-05 11:00:00+07'),
    (8, '20250000-0000-0000-0002-000000000008'::uuid, 'npwp', 'NPWP CV Karya Mandiri Interior.pdf', '2024-09-11', null, '2025-03-05 11:01:00+07'),
    (8, '20250000-0000-0000-0002-000000000008'::uuid, 'bank_statement', 'Surat Rekening Bank CV Karya Mandiri Interior.pdf', '2025-03-04', null, '2025-03-05 11:02:00+07'),
    (8, '20250000-0000-0000-0002-000000000008'::uuid, 'company_deed', 'Akta CV Karya Mandiri Interior.pdf', '2024-12-01', null, '2025-03-05 11:03:00+07')
),
numbered_docs AS (
  SELECT row_number() OVER (ORDER BY vendor_idx, document_type, original_name) AS rn, doc_seed.*
  FROM doc_seed
)
INSERT INTO vendor_documents (id, vendor_id, document_type, file_id, issue_date, expiry_date, verification_status, verified_by, verified_at, created_at)
SELECT
  ('20250000-0000-0000-0028-' || lpad((200 + rn)::text, 12, '0'))::uuid,
  vendor_id,
  document_type,
  ('20250000-0000-0000-0028-' || lpad((100 + rn)::text, 12, '0'))::uuid,
  issue_date,
  expiry_date,
  'verified',
  '20250000-0000-0000-0001-000000000002'::uuid,
  created_at + interval '2 days',
  created_at
FROM numbered_docs
ON CONFLICT (id) DO UPDATE SET
  vendor_id = EXCLUDED.vendor_id,
  document_type = EXCLUDED.document_type,
  file_id = EXCLUDED.file_id,
  issue_date = EXCLUDED.issue_date,
  expiry_date = EXCLUDED.expiry_date,
  verification_status = EXCLUDED.verification_status,
  verified_by = EXCLUDED.verified_by,
  verified_at = EXCLUDED.verified_at;

WITH legacy_contact_seed(contact_no, vendor_name, name, position, email, phone, contact_type, created_at) AS (
  VALUES
    (1, 'PT Baja Konstruksi Indonesia', 'Dedi Saputra', 'Sales Manager', 'dedi@bajakonstruksi.co.id', '+62-812-1100-001', 'sales', '2026-05-10 09:10:00+07'::timestamptz),
    (2, 'PT Baja Konstruksi Indonesia', 'Intan Pratiwi', 'Finance Officer', 'finance@bajakonstruksi.co.id', '+62-812-1100-002', 'finance', '2026-05-10 09:11:00+07'::timestamptz),
    (3, 'PT Semen Nusantara', 'Ari Wibowo', 'Key Account Executive', 'ari@semennusantara.co.id', '+62-812-1200-001', 'sales', '2026-05-10 09:12:00+07'::timestamptz),
    (4, 'PT Semen Nusantara', 'Mega Lestari', 'AR Supervisor', 'finance@semennusantara.co.id', '+62-812-1200-002', 'finance', '2026-05-10 09:13:00+07'::timestamptz),
    (5, 'CV Mitra Elektrik', 'Sigit Pranoto', 'Technical Lead', 'sigit@mitraelektrik.co.id', '+62-812-1300-001', 'technical', '2026-05-10 09:14:00+07'::timestamptz),
    (6, 'CV Mitra Elektrik', 'Maya Kartika', 'Commercial Admin', 'maya@mitraelektrik.co.id', '+62-812-1300-002', 'sales', '2026-05-10 09:15:00+07'::timestamptz),
    (7, 'PT Aluminium Perkasa', 'Rangga Permana', 'Project Sales Lead', 'rangga@alumperkasa.co.id', '+62-812-1400-001', 'sales', '2026-05-10 09:16:00+07'::timestamptz),
    (8, 'PT Aluminium Perkasa', 'Niken Sari', 'Legal and Contract Officer', 'legal@alumperkasa.co.id', '+62-812-1400-002', 'legal', '2026-05-10 09:17:00+07'::timestamptz),
    (9, 'PT Pipa Jaya Mandiri', 'Bayu Santoso', 'Area Sales Manager', 'bayu@pipajaya.co.id', '+62-812-1500-001', 'sales', '2026-05-10 09:18:00+07'::timestamptz),
    (10, 'PT Pipa Jaya Mandiri', 'Riska Amalia', 'Finance Admin', 'finance@pipajaya.co.id', '+62-812-1500-002', 'finance', '2026-05-10 09:19:00+07'::timestamptz)
)
INSERT INTO vendor_contacts (id, vendor_id, name, position, email, phone, contact_type, created_at)
SELECT
  ('20250000-0000-0000-0037-' || lpad(seed.contact_no::text, 12, '0'))::uuid,
  v.id,
  seed.name,
  seed.position,
  seed.email,
  seed.phone,
  seed.contact_type,
  seed.created_at
FROM legacy_contact_seed seed
JOIN vendors v ON v.vendor_name = seed.vendor_name
ON CONFLICT (id) DO UPDATE SET
  vendor_id = EXCLUDED.vendor_id,
  name = EXCLUDED.name,
  position = EXCLUDED.position,
  email = EXCLUDED.email,
  phone = EXCLUDED.phone,
  contact_type = EXCLUDED.contact_type;

WITH legacy_bank_seed(bank_no, vendor_name, bank_name, account_number, holder_name, branch, verification_status, verified_by, verified_at, created_at) AS (
  VALUES
    (21, 'PT Baja Konstruksi Indonesia', 'Bank Mandiri', '1220000101001', 'PT Baja Konstruksi Indonesia', 'Cikarang Industri', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2026-05-10 14:00:00+07'::timestamptz, '2026-05-10 09:20:00+07'::timestamptz),
    (22, 'PT Semen Nusantara', 'BCA', '0338000202002', 'PT Semen Nusantara', 'Cibinong', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2026-05-10 14:05:00+07'::timestamptz, '2026-05-10 09:21:00+07'::timestamptz),
    (23, 'CV Mitra Elektrik', 'BNI', '0091000303003', 'CV Mitra Elektrik', 'Jakarta Barat', 'pending', null, null, '2026-05-10 09:22:00+07'::timestamptz),
    (24, 'PT Aluminium Perkasa', 'BRI', '0099000404004', 'PT Aluminium Perkasa', 'Tangerang Kota', 'verified', '20250000-0000-0000-0001-000000000005'::uuid, '2026-05-10 14:10:00+07'::timestamptz, '2026-05-10 09:23:00+07'::timestamptz),
    (25, 'PT Pipa Jaya Mandiri', 'CIMB Niaga', '0888000505005', 'PT Pipa Jaya Mandiri', 'Balaraja', 'pending', null, null, '2026-05-10 09:24:00+07'::timestamptz)
)
INSERT INTO vendor_bank_accounts (
  id, vendor_id, bank_name, account_number_encrypted, holder_name, currency, branch,
  verification_status, verified_by, verified_at, created_at
)
SELECT
  ('20250000-0000-0000-0037-' || lpad(seed.bank_no::text, 12, '0'))::uuid,
  v.id,
  seed.bank_name,
  convert_to(seed.account_number, 'UTF8'),
  seed.holder_name,
  'IDR',
  seed.branch,
  seed.verification_status,
  seed.verified_by,
  seed.verified_at,
  seed.created_at
FROM legacy_bank_seed seed
JOIN vendors v ON v.vendor_name = seed.vendor_name
ON CONFLICT (id) DO UPDATE SET
  vendor_id = EXCLUDED.vendor_id,
  bank_name = EXCLUDED.bank_name,
  account_number_encrypted = EXCLUDED.account_number_encrypted,
  holder_name = EXCLUDED.holder_name,
  currency = EXCLUDED.currency,
  branch = EXCLUDED.branch,
  verification_status = EXCLUDED.verification_status,
  verified_by = EXCLUDED.verified_by,
  verified_at = EXCLUDED.verified_at;

WITH legacy_doc_seed(vendor_idx, vendor_name, document_type, original_name, issue_date, expiry_date, created_at) AS (
  VALUES
    (1, 'PT Baja Konstruksi Indonesia', 'nib', 'NIB PT Baja Konstruksi Indonesia.pdf', '2024-11-01'::date, '2029-11-01'::date, '2026-05-10 09:30:00+07'::timestamptz),
    (1, 'PT Baja Konstruksi Indonesia', 'npwp', 'NPWP PT Baja Konstruksi Indonesia.pdf', '2024-11-01', null, '2026-05-10 09:31:00+07'),
    (1, 'PT Baja Konstruksi Indonesia', 'bank_statement', 'Surat Rekening Bank PT Baja Konstruksi Indonesia.pdf', '2026-05-01', null, '2026-05-10 09:32:00+07'),
    (1, 'PT Baja Konstruksi Indonesia', 'product_certificate', 'Mill Certificate Baja Konstruksi 2026.pdf', '2026-01-15', '2027-01-15', '2026-05-10 09:33:00+07'),
    (2, 'PT Semen Nusantara', 'nib', 'NIB PT Semen Nusantara.pdf', '2024-11-05', '2029-11-05', '2026-05-10 09:34:00+07'),
    (2, 'PT Semen Nusantara', 'npwp', 'NPWP PT Semen Nusantara.pdf', '2024-11-05', null, '2026-05-10 09:35:00+07'),
    (2, 'PT Semen Nusantara', 'bank_statement', 'Surat Rekening Bank PT Semen Nusantara.pdf', '2026-05-01', null, '2026-05-10 09:36:00+07'),
    (2, 'PT Semen Nusantara', 'product_certificate', 'Sertifikat SNI Semen Nusantara PCC.pdf', '2025-08-01', '2027-08-01', '2026-05-10 09:37:00+07'),
    (3, 'CV Mitra Elektrik', 'nib', 'NIB CV Mitra Elektrik.pdf', '2024-10-20', '2029-10-20', '2026-05-10 09:38:00+07'),
    (3, 'CV Mitra Elektrik', 'npwp', 'NPWP CV Mitra Elektrik.pdf', '2024-10-20', null, '2026-05-10 09:39:00+07'),
    (3, 'CV Mitra Elektrik', 'bank_statement', 'Surat Rekening Bank CV Mitra Elektrik.pdf', '2026-05-01', null, '2026-05-10 09:40:00+07'),
    (3, 'CV Mitra Elektrik', 'sbu', 'SBU Instalasi Elektrikal CV Mitra Elektrik.pdf', '2025-01-01', '2027-01-01', '2026-05-10 09:41:00+07'),
    (4, 'PT Aluminium Perkasa', 'nib', 'NIB PT Aluminium Perkasa.pdf', '2024-09-15', '2029-09-15', '2026-05-10 09:42:00+07'),
    (4, 'PT Aluminium Perkasa', 'npwp', 'NPWP PT Aluminium Perkasa.pdf', '2024-09-15', null, '2026-05-10 09:43:00+07'),
    (4, 'PT Aluminium Perkasa', 'bank_statement', 'Surat Rekening Bank PT Aluminium Perkasa.pdf', '2026-05-01', null, '2026-05-10 09:44:00+07'),
    (4, 'PT Aluminium Perkasa', 'iso_certificate', 'ISO 9001 PT Aluminium Perkasa.pdf', '2025-03-01', '2028-03-01', '2026-05-10 09:45:00+07'),
    (5, 'PT Pipa Jaya Mandiri', 'nib', 'NIB PT Pipa Jaya Mandiri.pdf', '2024-09-20', '2029-09-20', '2026-05-10 09:46:00+07'),
    (5, 'PT Pipa Jaya Mandiri', 'npwp', 'NPWP PT Pipa Jaya Mandiri.pdf', '2024-09-20', null, '2026-05-10 09:47:00+07'),
    (5, 'PT Pipa Jaya Mandiri', 'bank_statement', 'Surat Rekening Bank PT Pipa Jaya Mandiri.pdf', '2026-05-01', null, '2026-05-10 09:48:00+07'),
    (5, 'PT Pipa Jaya Mandiri', 'product_certificate', 'Sertifikat Produk PPR PT Pipa Jaya Mandiri.pdf', '2025-06-01', '2027-06-01', '2026-05-10 09:49:00+07')
),
numbered_docs AS (
  SELECT row_number() OVER (ORDER BY vendor_idx, document_type, original_name) AS rn, legacy_doc_seed.*
  FROM legacy_doc_seed
)
INSERT INTO files (id, original_name, stored_name, storage_path, mime_type, size_bytes, checksum, scan_status, uploaded_by, created_at)
SELECT
  ('20250000-0000-0000-0037-' || lpad((100 + seed.rn)::text, 12, '0'))::uuid,
  seed.original_name,
  lower(replace(seed.original_name, ' ', '_')),
  'vendor-documents/legacy/' || seed.vendor_idx || '/' || lower(replace(seed.original_name, ' ', '_')),
  'application/pdf',
  175000 + seed.rn * 6400,
  md5(seed.original_name || v.id::text),
  'clean',
  '20250000-0000-0000-0001-000000000002'::uuid,
  seed.created_at
FROM numbered_docs seed
JOIN vendors v ON v.vendor_name = seed.vendor_name
ON CONFLICT (id) DO UPDATE SET
  original_name = EXCLUDED.original_name,
  stored_name = EXCLUDED.stored_name,
  storage_path = EXCLUDED.storage_path,
  mime_type = EXCLUDED.mime_type,
  size_bytes = EXCLUDED.size_bytes,
  checksum = EXCLUDED.checksum,
  scan_status = EXCLUDED.scan_status;

WITH legacy_doc_seed(vendor_idx, vendor_name, document_type, original_name, issue_date, expiry_date, created_at) AS (
  VALUES
    (1, 'PT Baja Konstruksi Indonesia', 'nib', 'NIB PT Baja Konstruksi Indonesia.pdf', '2024-11-01'::date, '2029-11-01'::date, '2026-05-10 09:30:00+07'::timestamptz),
    (1, 'PT Baja Konstruksi Indonesia', 'npwp', 'NPWP PT Baja Konstruksi Indonesia.pdf', '2024-11-01', null, '2026-05-10 09:31:00+07'),
    (1, 'PT Baja Konstruksi Indonesia', 'bank_statement', 'Surat Rekening Bank PT Baja Konstruksi Indonesia.pdf', '2026-05-01', null, '2026-05-10 09:32:00+07'),
    (1, 'PT Baja Konstruksi Indonesia', 'product_certificate', 'Mill Certificate Baja Konstruksi 2026.pdf', '2026-01-15', '2027-01-15', '2026-05-10 09:33:00+07'),
    (2, 'PT Semen Nusantara', 'nib', 'NIB PT Semen Nusantara.pdf', '2024-11-05', '2029-11-05', '2026-05-10 09:34:00+07'),
    (2, 'PT Semen Nusantara', 'npwp', 'NPWP PT Semen Nusantara.pdf', '2024-11-05', null, '2026-05-10 09:35:00+07'),
    (2, 'PT Semen Nusantara', 'bank_statement', 'Surat Rekening Bank PT Semen Nusantara.pdf', '2026-05-01', null, '2026-05-10 09:36:00+07'),
    (2, 'PT Semen Nusantara', 'product_certificate', 'Sertifikat SNI Semen Nusantara PCC.pdf', '2025-08-01', '2027-08-01', '2026-05-10 09:37:00+07'),
    (3, 'CV Mitra Elektrik', 'nib', 'NIB CV Mitra Elektrik.pdf', '2024-10-20', '2029-10-20', '2026-05-10 09:38:00+07'),
    (3, 'CV Mitra Elektrik', 'npwp', 'NPWP CV Mitra Elektrik.pdf', '2024-10-20', null, '2026-05-10 09:39:00+07'),
    (3, 'CV Mitra Elektrik', 'bank_statement', 'Surat Rekening Bank CV Mitra Elektrik.pdf', '2026-05-01', null, '2026-05-10 09:40:00+07'),
    (3, 'CV Mitra Elektrik', 'sbu', 'SBU Instalasi Elektrikal CV Mitra Elektrik.pdf', '2025-01-01', '2027-01-01', '2026-05-10 09:41:00+07'),
    (4, 'PT Aluminium Perkasa', 'nib', 'NIB PT Aluminium Perkasa.pdf', '2024-09-15', '2029-09-15', '2026-05-10 09:42:00+07'),
    (4, 'PT Aluminium Perkasa', 'npwp', 'NPWP PT Aluminium Perkasa.pdf', '2024-09-15', null, '2026-05-10 09:43:00+07'),
    (4, 'PT Aluminium Perkasa', 'bank_statement', 'Surat Rekening Bank PT Aluminium Perkasa.pdf', '2026-05-01', null, '2026-05-10 09:44:00+07'),
    (4, 'PT Aluminium Perkasa', 'iso_certificate', 'ISO 9001 PT Aluminium Perkasa.pdf', '2025-03-01', '2028-03-01', '2026-05-10 09:45:00+07'),
    (5, 'PT Pipa Jaya Mandiri', 'nib', 'NIB PT Pipa Jaya Mandiri.pdf', '2024-09-20', '2029-09-20', '2026-05-10 09:46:00+07'),
    (5, 'PT Pipa Jaya Mandiri', 'npwp', 'NPWP PT Pipa Jaya Mandiri.pdf', '2024-09-20', null, '2026-05-10 09:47:00+07'),
    (5, 'PT Pipa Jaya Mandiri', 'bank_statement', 'Surat Rekening Bank PT Pipa Jaya Mandiri.pdf', '2026-05-01', null, '2026-05-10 09:48:00+07'),
    (5, 'PT Pipa Jaya Mandiri', 'product_certificate', 'Sertifikat Produk PPR PT Pipa Jaya Mandiri.pdf', '2025-06-01', '2027-06-01', '2026-05-10 09:49:00+07')
),
numbered_docs AS (
  SELECT row_number() OVER (ORDER BY vendor_idx, document_type, original_name) AS rn, legacy_doc_seed.*
  FROM legacy_doc_seed
)
INSERT INTO vendor_documents (id, vendor_id, document_type, file_id, issue_date, expiry_date, verification_status, verified_by, verified_at, created_at)
SELECT
  ('20250000-0000-0000-0037-' || lpad((200 + seed.rn)::text, 12, '0'))::uuid,
  v.id,
  seed.document_type,
  ('20250000-0000-0000-0037-' || lpad((100 + seed.rn)::text, 12, '0'))::uuid,
  seed.issue_date,
  seed.expiry_date,
  'verified',
  '20250000-0000-0000-0001-000000000002'::uuid,
  seed.created_at + interval '2 days',
  seed.created_at
FROM numbered_docs seed
JOIN vendors v ON v.vendor_name = seed.vendor_name
ON CONFLICT (id) DO UPDATE SET
  vendor_id = EXCLUDED.vendor_id,
  document_type = EXCLUDED.document_type,
  file_id = EXCLUDED.file_id,
  issue_date = EXCLUDED.issue_date,
  expiry_date = EXCLUDED.expiry_date,
  verification_status = EXCLUDED.verification_status,
  verified_by = EXCLUDED.verified_by,
  verified_at = EXCLUDED.verified_at;

INSERT INTO catalog_materials (
  id, vendor_id, category, subcategory, name, brand, specification, unit,
  indicative_price, currency, price_validity_days, status, unspsc_code,
  internal_category, approved_by, approved_at, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0028-000000000301', '20250000-0000-0000-0002-000000000001', 'Ready Mix Concrete', 'Structural Concrete', 'Ready Mix K-300 Slump 12', 'Beton Prima', 'Mutu K-300, slump 12 +/- 2 cm, termasuk mobilisasi mixer area Jabodetabek', 'm3', 910000, 'IDR', 30, 'approved', '30111505', 'Concrete', '20250000-0000-0000-0001-000000000002', '2025-01-16 15:00:00+07', '2025-01-10 09:00:00+07', '2025-01-16 15:00:00+07'),
  ('20250000-0000-0000-0028-000000000302', '20250000-0000-0000-0002-000000000001', 'Ready Mix Concrete', 'Structural Concrete', 'Ready Mix K-350 Slump 12', 'Beton Prima', 'Mutu K-350 untuk pile cap dan podium', 'm3', 980000, 'IDR', 30, 'approved', '30111505', 'Concrete', '20250000-0000-0000-0001-000000000002', '2025-01-16 15:05:00+07', '2025-01-10 09:05:00+07', '2025-01-16 15:05:00+07'),
  ('20250000-0000-0000-0028-000000000303', '20250000-0000-0000-0002-000000000002', 'Steel', 'Rebar', 'Besi Beton Ulir D16', 'BNF Steel', 'SNI 2052:2017, panjang 12 meter, yield strength 400 MPa', 'batang', 128000, 'IDR', 21, 'approved', '30102404', 'Reinforcement Steel', '20250000-0000-0000-0001-000000000002', '2025-01-17 15:00:00+07', '2025-01-11 09:00:00+07', '2025-01-17 15:00:00+07'),
  ('20250000-0000-0000-0028-000000000304', '20250000-0000-0000-0002-000000000003', 'MEP', 'Electrical', 'Panel LVMDP 2500A', 'Sinergi Panel', 'Panel low voltage lengkap ACB, metering, dan shop drawing approval', 'unit', 725000000, 'IDR', 45, 'approved', '39121103', 'Electrical Panel', '20250000-0000-0000-0001-000000000002', '2025-01-20 15:00:00+07', '2025-01-14 09:00:00+07', '2025-01-20 15:00:00+07'),
  ('20250000-0000-0000-0028-000000000305', '20250000-0000-0000-0002-000000000005', 'Finishing', 'Tiles', 'Homogeneous Tile 60x60 Matte', 'Keramik Abadi', 'Porcelain homogeneous tile, PEI 4, warna warm grey', 'm2', 145000, 'IDR', 60, 'approved', '30131704', 'Finishing Material', '20250000-0000-0000-0001-000000000002', '2025-02-14 15:00:00+07', '2025-02-07 09:00:00+07', '2025-02-14 15:00:00+07'),
  ('20250000-0000-0000-0028-000000000306', '20250000-0000-0000-0002-000000000007', 'Renewable Energy', 'Solar Panel', 'Panel Surya Mono 550Wp', 'SuryaMax', 'Mono PERC 550Wp, termasuk mounting dan DC cable standard', 'panel', 2150000, 'IDR', 30, 'submitted', '26111704', 'Solar Power', null, null, '2026-05-10 09:00:00+07', '2026-05-10 09:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  category = EXCLUDED.category,
  subcategory = EXCLUDED.subcategory,
  name = EXCLUDED.name,
  brand = EXCLUDED.brand,
  specification = EXCLUDED.specification,
  unit = EXCLUDED.unit,
  indicative_price = EXCLUDED.indicative_price,
  currency = EXCLUDED.currency,
  price_validity_days = EXCLUDED.price_validity_days,
  status = EXCLUDED.status,
  approved_by = EXCLUDED.approved_by,
  approved_at = EXCLUDED.approved_at,
  updated_at = EXCLUDED.updated_at;

INSERT INTO catalog_services (
  id, vendor_id, category, service_name, scope_description, experience_years,
  manpower_capacity, service_coverage_area, certifications, status, unspsc_code,
  internal_category, approved_by, approved_at, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0028-000000000401', '20250000-0000-0000-0002-000000000003', 'MEP Contractor', 'Design and Build MEP High Rise', 'Pekerjaan elektrikal, plumbing, fire fighting, HVAC, testing commissioning, dan as-built drawing.', 14, 180, 'Nasional', 'ISO 9001, SBUJK MEP, SMK3', 'approved', '72151500', 'MEP Works', '20250000-0000-0000-0001-000000000002', '2025-01-20 15:10:00+07', '2025-01-14 09:10:00+07', '2025-01-20 15:10:00+07'),
  ('20250000-0000-0000-0028-000000000402', '20250000-0000-0000-0002-000000000004', 'Vertical Transportation', 'Supply Install Passenger Lift', 'Supply, install, testing commissioning, permit support, dan maintenance awal elevator passenger.', 11, 45, 'Jawa', 'Authorized distributor, ISO 45001', 'approved', '72154000', 'Elevator Works', '20250000-0000-0000-0001-000000000002', '2025-02-12 15:00:00+07', '2025-02-05 09:10:00+07', '2025-02-12 15:00:00+07'),
  ('20250000-0000-0000-0028-000000000403', '20250000-0000-0000-0002-000000000006', 'Landscape Contractor', 'Softscape and Hardscape Residential Area', 'Pekerjaan tanaman, irrigation, pedestrian path, taman tematik, dan pemeliharaan awal.', 13, 85, 'Jabodetabek', 'SMK3, Ahli K3 Umum', 'approved', '72102902', 'Landscape Works', '20250000-0000-0000-0001-000000000002', '2025-02-14 15:00:00+07', '2025-02-08 09:10:00+07', '2025-02-14 15:00:00+07'),
  ('20250000-0000-0000-0028-000000000404', '20250000-0000-0000-0002-000000000008', 'Interior Contractor', 'Apartment Unit Interior Fit Out', 'Pekerjaan built-in furniture, kitchen cabinet, wardrobe, dan loose furniture.', 8, 40, 'Jabodetabek', 'Portfolio residential 2023-2024', 'rejected', '72153600', 'Interior Works', null, null, '2025-03-06 09:10:00+07', '2026-04-11 10:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  category = EXCLUDED.category,
  service_name = EXCLUDED.service_name,
  scope_description = EXCLUDED.scope_description,
  experience_years = EXCLUDED.experience_years,
  manpower_capacity = EXCLUDED.manpower_capacity,
  status = EXCLUDED.status,
  rejection_reason = CASE WHEN EXCLUDED.status = 'rejected' THEN 'Dokumen portfolio belum cukup membuktikan kapasitas proyek high-rise.' ELSE null END,
  approved_by = EXCLUDED.approved_by,
  approved_at = EXCLUDED.approved_at,
  updated_at = EXCLUDED.updated_at;

INSERT INTO projects (id, project_code, name, location, start_date, end_date, status, created_by, created_at, updated_at)
VALUES
  ('20250000-0000-0000-0003-000000000001', 'PRJ2025001', 'Emerald Residence Tower A', 'Jl. TB Simatupang, Jakarta Selatan', '2025-01-15', '2026-08-31', 'active', '20250000-0000-0000-0001-000000000003', '2025-01-06 09:00:00+07', '2026-05-01 09:00:00+07'),
  ('20250000-0000-0000-0003-000000000002', 'PRJ2025002', 'Sentra Niaga Bekasi Phase 2', 'Bekasi Timur, Jawa Barat', '2025-03-10', '2026-04-30', 'completed', '20250000-0000-0000-0001-000000000003', '2025-02-03 09:00:00+07', '2026-05-02 09:00:00+07'),
  ('20250000-0000-0000-0003-000000000003', 'PRJ2025003', 'Serpong Garden Townhouse', 'Serpong, Tangerang Selatan', '2025-09-01', '2027-03-31', 'active', '20250000-0000-0000-0001-000000000003', '2025-07-15 09:00:00+07', '2026-05-20 09:00:00+07')
ON CONFLICT (project_code) DO UPDATE SET
  name = EXCLUDED.name,
  location = EXCLUDED.location,
  start_date = EXCLUDED.start_date,
  end_date = EXCLUDED.end_date,
  status = EXCLUDED.status,
  created_by = EXCLUDED.created_by,
  updated_at = EXCLUDED.updated_at;

INSERT INTO wbs (id, project_id, parent_id, code, name, level, created_at)
VALUES
  ('20250000-0000-0000-0004-000000000001', '20250000-0000-0000-0003-000000000001', null, '1.0', 'Preliminaries and Mobilization', 1, '2025-01-07 09:00:00+07'),
  ('20250000-0000-0000-0004-000000000002', '20250000-0000-0000-0003-000000000001', null, '2.0', 'Structural Works', 1, '2025-01-07 09:10:00+07'),
  ('20250000-0000-0000-0004-000000000003', '20250000-0000-0000-0003-000000000001', null, '3.0', 'MEP Works', 1, '2025-01-07 09:20:00+07'),
  ('20250000-0000-0000-0004-000000000004', '20250000-0000-0000-0003-000000000001', null, '4.0', 'Finishing and Vertical Transport', 1, '2025-01-07 09:30:00+07'),
  ('20250000-0000-0000-0004-000000000005', '20250000-0000-0000-0003-000000000002', null, '1.0', 'Civil and Structure', 1, '2025-02-05 09:00:00+07'),
  ('20250000-0000-0000-0004-000000000006', '20250000-0000-0000-0003-000000000002', null, '2.0', 'Finishing Commercial Block', 1, '2025-02-05 09:10:00+07'),
  ('20250000-0000-0000-0004-000000000007', '20250000-0000-0000-0003-000000000002', null, '3.0', 'Landscape and Public Realm', 1, '2025-02-05 09:20:00+07'),
  ('20250000-0000-0000-0004-000000000008', '20250000-0000-0000-0003-000000000003', null, '1.0', 'Infrastructure Works', 1, '2025-07-18 09:00:00+07'),
  ('20250000-0000-0000-0004-000000000009', '20250000-0000-0000-0003-000000000003', null, '2.0', 'Townhouse Structure', 1, '2025-07-18 09:10:00+07'),
  ('20250000-0000-0000-0004-000000000010', '20250000-0000-0000-0003-000000000003', null, '3.0', 'Energy and Utilities', 1, '2025-07-18 09:20:00+07')
ON CONFLICT (project_id, code) DO UPDATE SET
  name = EXCLUDED.name,
  level = EXCLUDED.level;

INSERT INTO cost_codes (id, project_id, code, name, category, created_at)
VALUES
  ('20250000-0000-0000-0005-000000000001', '20250000-0000-0000-0003-000000000001', 'MAT-CONC', 'Ready Mix Concrete', 'Material', '2025-01-07 10:00:00+07'),
  ('20250000-0000-0000-0005-000000000002', '20250000-0000-0000-0003-000000000001', 'MAT-REBAR', 'Reinforcement Steel', 'Material', '2025-01-07 10:05:00+07'),
  ('20250000-0000-0000-0005-000000000003', '20250000-0000-0000-0003-000000000001', 'SRV-MEP', 'MEP Contractor Package', 'Subcontractor', '2025-01-07 10:10:00+07'),
  ('20250000-0000-0000-0005-000000000004', '20250000-0000-0000-0003-000000000001', 'SRV-LIFT', 'Passenger Lift Package', 'Subcontractor', '2025-01-07 10:15:00+07'),
  ('20250000-0000-0000-0005-000000000005', '20250000-0000-0000-0003-000000000002', 'MAT-TILE', 'Floor and Wall Tiles', 'Material', '2025-02-05 10:00:00+07'),
  ('20250000-0000-0000-0005-000000000006', '20250000-0000-0000-0003-000000000002', 'SRV-LAND', 'Landscape Works', 'Subcontractor', '2025-02-05 10:05:00+07'),
  ('20250000-0000-0000-0005-000000000007', '20250000-0000-0000-0003-000000000003', 'SRV-INFRA', 'Infrastructure and Drainage', 'Subcontractor', '2025-07-18 10:00:00+07'),
  ('20250000-0000-0000-0005-000000000008', '20250000-0000-0000-0003-000000000003', 'MAT-SOLAR', 'Solar Panel and Power Backup', 'Material', '2025-07-18 10:05:00+07')
ON CONFLICT (project_id, code) DO UPDATE SET
  name = EXCLUDED.name,
  category = EXCLUDED.category;

INSERT INTO budget_lines (
  id, project_id, wbs_id, cost_code_id, original_budget, approved_budget, revised_budget,
  committed_cost, actual_cost, forecast_final_cost, is_locked, locked_at, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0006-000000000001', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000002', '20250000-0000-0000-0005-000000000001', 3500000000, 3500000000, 3500000000, 2226000000, 2226000000, 2320000000, true, '2025-01-20 17:00:00+07', '2025-01-08 09:00:00+07', '2026-05-01 09:00:00+07'),
  ('20250000-0000-0000-0006-000000000002', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000002', '20250000-0000-0000-0005-000000000002', 4200000000, 4200000000, 4200000000, 3055600000, 3055600000, 3180000000, true, '2025-01-20 17:00:00+07', '2025-01-08 09:10:00+07', '2026-05-01 09:00:00+07'),
  ('20250000-0000-0000-0006-000000000003', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000003', '20250000-0000-0000-0005-000000000003', 14000000000, 14000000000, 14350000000, 12150000000, 5400000000, 12800000000, true, '2025-01-20 17:00:00+07', '2025-01-08 09:20:00+07', '2026-05-01 09:00:00+07'),
  ('20250000-0000-0000-0006-000000000004', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000004', '20250000-0000-0000-0005-000000000004', 6200000000, 6200000000, 6200000000, 5250000000, 0, 5250000000, true, '2026-01-15 17:00:00+07', '2025-01-08 09:30:00+07', '2026-05-01 09:00:00+07'),
  ('20250000-0000-0000-0006-000000000005', '20250000-0000-0000-0003-000000000002', '20250000-0000-0000-0004-000000000006', '20250000-0000-0000-0005-000000000005', 2800000000, 2800000000, 2800000000, 2208000000, 2208000000, 2208000000, true, '2025-03-03 17:00:00+07', '2025-02-06 09:00:00+07', '2026-04-28 09:00:00+07'),
  ('20250000-0000-0000-0006-000000000006', '20250000-0000-0000-0003-000000000002', '20250000-0000-0000-0004-000000000007', '20250000-0000-0000-0005-000000000006', 1500000000, 1500000000, 1500000000, 1150000000, 1150000000, 1150000000, true, '2025-03-03 17:00:00+07', '2025-02-06 09:10:00+07', '2026-04-28 09:00:00+07'),
  ('20250000-0000-0000-0006-000000000007', '20250000-0000-0000-0003-000000000003', '20250000-0000-0000-0004-000000000008', '20250000-0000-0000-0005-000000000007', 9500000000, 9500000000, 9500000000, 8700000000, 1850000000, 8700000000, true, '2025-08-15 17:00:00+07', '2025-07-20 09:00:00+07', '2026-05-20 09:00:00+07'),
  ('20250000-0000-0000-0006-000000000008', '20250000-0000-0000-0003-000000000003', '20250000-0000-0000-0004-000000000010', '20250000-0000-0000-0005-000000000008', 1250000000, 1250000000, 1250000000, 0, 0, 1250000000, false, null, '2025-07-20 09:10:00+07', '2026-05-20 09:00:00+07')
ON CONFLICT (project_id, wbs_id, cost_code_id) DO UPDATE SET
  original_budget = EXCLUDED.original_budget,
  approved_budget = EXCLUDED.approved_budget,
  revised_budget = EXCLUDED.revised_budget,
  committed_cost = EXCLUDED.committed_cost,
  actual_cost = EXCLUDED.actual_cost,
  forecast_final_cost = EXCLUDED.forecast_final_cost,
  is_locked = EXCLUDED.is_locked,
  locked_at = EXCLUDED.locked_at,
  updated_at = EXCLUDED.updated_at;

INSERT INTO procurement_plans (id, project_id, plan_name, fiscal_year, status, approved_by, approved_at, locked_at, created_by, created_at, updated_at)
VALUES
  ('20250000-0000-0000-0007-000000000001', '20250000-0000-0000-0003-000000000001', 'Procurement Plan 2025 - Emerald Residence Tower A', 2025, 'locked', '20250000-0000-0000-0001-000000000007', '2025-01-22 16:30:00+07', '2025-01-23 09:00:00+07', '20250000-0000-0000-0001-000000000001', '2025-01-10 09:00:00+07', '2025-01-23 09:00:00+07'),
  ('20250000-0000-0000-0007-000000000002', '20250000-0000-0000-0003-000000000001', 'Procurement Plan 2026 - Emerald Residence Tower A', 2026, 'approved', '20250000-0000-0000-0001-000000000007', '2026-01-12 16:30:00+07', null, '20250000-0000-0000-0001-000000000001', '2026-01-05 09:00:00+07', '2026-01-12 16:30:00+07'),
  ('20250000-0000-0000-0007-000000000003', '20250000-0000-0000-0003-000000000002', 'Procurement Plan 2025 - Sentra Niaga Bekasi Phase 2', 2025, 'locked', '20250000-0000-0000-0001-000000000007', '2025-03-05 16:30:00+07', '2025-03-06 09:00:00+07', '20250000-0000-0000-0001-000000000001', '2025-02-10 09:00:00+07', '2025-03-06 09:00:00+07'),
  ('20250000-0000-0000-0007-000000000004', '20250000-0000-0000-0003-000000000003', 'Procurement Plan 2026 - Serpong Garden Townhouse', 2026, 'approved', '20250000-0000-0000-0001-000000000007', '2026-01-18 16:30:00+07', null, '20250000-0000-0000-0001-000000000001', '2026-01-08 09:00:00+07', '2026-01-18 16:30:00+07')
ON CONFLICT (id) DO UPDATE SET
  plan_name = EXCLUDED.plan_name,
  fiscal_year = EXCLUDED.fiscal_year,
  status = EXCLUDED.status,
  approved_by = EXCLUDED.approved_by,
  approved_at = EXCLUDED.approved_at,
  locked_at = EXCLUDED.locked_at,
  updated_at = EXCLUDED.updated_at;

INSERT INTO procurement_packages (
  id, plan_id, package_code, description, wbs_id, cost_code_id, budget_line_id,
  estimated_value, procurement_route, risk_level, planned_rfq_date, planned_po_date,
  planned_delivery_date, status, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0008-000000000001', '20250000-0000-0000-0007-000000000001', 'PKG-STR-CONC-001', 'Ready mix concrete supply for pile cap, basement slab, and podium structure.', '20250000-0000-0000-0004-000000000002', '20250000-0000-0000-0005-000000000001', '20250000-0000-0000-0006-000000000001', 2450000000, 'competitive_rfq', 'medium', '2025-02-12', '2025-03-10', '2025-03-20', 'completed', '2025-01-23 10:00:00+07', '2025-05-10 09:00:00+07'),
  ('20250000-0000-0000-0008-000000000002', '20250000-0000-0000-0007-000000000001', 'PKG-STR-REBAR-001', 'Reinforcement steel supply for Tower A structural frame.', '20250000-0000-0000-0004-000000000002', '20250000-0000-0000-0005-000000000002', '20250000-0000-0000-0006-000000000002', 3300000000, 'competitive_rfq', 'medium', '2025-03-10', '2025-04-05', '2025-04-20', 'completed', '2025-01-23 10:10:00+07', '2025-08-15 09:00:00+07'),
  ('20250000-0000-0000-0008-000000000003', '20250000-0000-0000-0007-000000000001', 'PKG-MEP-MAIN-001', 'Main MEP design, supply, installation, testing, commissioning, and as-built documentation.', '20250000-0000-0000-0004-000000000003', '20250000-0000-0000-0005-000000000003', '20250000-0000-0000-0006-000000000003', 12200000000, 'two_envelope_tender', 'high', '2025-07-20', '2025-09-20', '2026-07-15', 'in_progress', '2025-01-23 10:20:00+07', '2026-05-10 09:00:00+07'),
  ('20250000-0000-0000-0008-000000000004', '20250000-0000-0000-0007-000000000002', 'PKG-LFT-001', 'Passenger lift supply and installation for Tower A.', '20250000-0000-0000-0004-000000000004', '20250000-0000-0000-0005-000000000004', '20250000-0000-0000-0006-000000000004', 5450000000, 'formal_tender', 'high', '2026-01-20', '2026-03-01', '2026-10-10', 'in_progress', '2026-01-12 10:00:00+07', '2026-05-10 09:00:00+07'),
  ('20250000-0000-0000-0008-000000000005', '20250000-0000-0000-0007-000000000003', 'PKG-FIN-TILE-001', 'Homogeneous tile supply for commercial block public area.', '20250000-0000-0000-0004-000000000006', '20250000-0000-0000-0005-000000000005', '20250000-0000-0000-0006-000000000005', 2250000000, 'simple_rfq', 'low', '2025-09-22', '2025-10-15', '2025-11-20', 'completed', '2025-03-06 10:00:00+07', '2026-01-15 09:00:00+07'),
  ('20250000-0000-0000-0008-000000000006', '20250000-0000-0000-0007-000000000003', 'PKG-LAND-001', 'Landscape final works and maintenance for commercial plaza handover.', '20250000-0000-0000-0004-000000000007', '20250000-0000-0000-0005-000000000006', '20250000-0000-0000-0006-000000000006', 1200000000, 'direct_appointment', 'medium', '2026-02-20', '2026-03-10', '2026-04-20', 'completed', '2025-03-06 10:10:00+07', '2026-04-25 09:00:00+07'),
  ('20250000-0000-0000-0008-000000000007', '20250000-0000-0000-0007-000000000004', 'PKG-INF-DRAIN-001', 'Townhouse estate road, drainage, and utility corridor works.', '20250000-0000-0000-0004-000000000008', '20250000-0000-0000-0005-000000000007', '20250000-0000-0000-0006-000000000007', 8750000000, 'formal_tender', 'high', '2026-03-10', '2026-04-20', '2026-11-30', 'in_progress', '2026-01-18 10:00:00+07', '2026-05-20 09:00:00+07'),
  ('20250000-0000-0000-0008-000000000008', '20250000-0000-0000-0007-000000000004', 'PKG-UTL-SOLAR-001', 'Solar panel pilot package for clubhouse and sales gallery.', '20250000-0000-0000-0004-000000000010', '20250000-0000-0000-0005-000000000008', '20250000-0000-0000-0006-000000000008', 1180000000, 'competitive_rfq', 'medium', '2026-05-20', '2026-06-15', '2026-08-01', 'planned', '2026-01-18 10:10:00+07', '2026-05-20 09:00:00+07')
ON CONFLICT (plan_id, package_code) DO UPDATE SET
  description = EXCLUDED.description,
  estimated_value = EXCLUDED.estimated_value,
  procurement_route = EXCLUDED.procurement_route,
  risk_level = EXCLUDED.risk_level,
  planned_rfq_date = EXCLUDED.planned_rfq_date,
  planned_po_date = EXCLUDED.planned_po_date,
  planned_delivery_date = EXCLUDED.planned_delivery_date,
  status = EXCLUDED.status,
  updated_at = EXCLUDED.updated_at;

INSERT INTO purchase_requests (
  id, pr_number, project_id, wbs_id, cost_code_id, budget_line_id, title, description,
  priority, required_date, estimated_value, status, budget_check_passed, budget_check_at,
  submitted_by, submitted_at, created_by, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0009-000000000001', 'PR-2025-0001', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000002', '20250000-0000-0000-0005-000000000001', '20250000-0000-0000-0006-000000000001', 'Ready Mix Concrete for Tower A Foundation', 'Permintaan ready mix K-300 dan K-350 untuk pile cap, raft slab, dan podium tahap awal.', 'high', '2025-03-20', 2450000000, 'completed', true, '2025-02-11 10:00:00+07', '20250000-0000-0000-0001-000000000003', '2025-02-10 15:30:00+07', '20250000-0000-0000-0001-000000000003', '2025-02-10 09:00:00+07', '2025-05-10 09:00:00+07'),
  ('20250000-0000-0000-0009-000000000002', 'PR-2025-0002', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000002', '20250000-0000-0000-0005-000000000002', '20250000-0000-0000-0006-000000000002', 'Reinforcement Steel for Tower A Structure', 'Kebutuhan besi beton ulir D16, D19, dan wiremesh untuk struktur basement sampai lantai 10.', 'high', '2025-04-20', 3300000000, 'completed', true, '2025-03-06 10:00:00+07', '20250000-0000-0000-0001-000000000003', '2025-03-05 15:00:00+07', '20250000-0000-0000-0001-000000000003', '2025-03-05 09:00:00+07', '2025-08-15 09:00:00+07'),
  ('20250000-0000-0000-0009-000000000003', 'PR-2025-0003', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000003', '20250000-0000-0000-0005-000000000003', '20250000-0000-0000-0006-000000000003', 'Main MEP Works for Tower A', 'Design and build MEP package termasuk HVAC, plumbing, fire fighting, electrical, testing commissioning.', 'urgent', '2026-07-15', 12200000000, 'in_procurement', true, '2025-07-15 10:00:00+07', '20250000-0000-0000-0001-000000000003', '2025-07-14 15:00:00+07', '20250000-0000-0000-0001-000000000003', '2025-07-14 09:00:00+07', '2026-05-10 09:00:00+07'),
  ('20250000-0000-0000-0009-000000000004', 'PR-2025-0004', '20250000-0000-0000-0003-000000000002', '20250000-0000-0000-0004-000000000006', '20250000-0000-0000-0005-000000000005', '20250000-0000-0000-0006-000000000005', 'Homogeneous Tile for Commercial Block', 'Supply homogeneous tile 60x60, tile adhesive, dan grout untuk area publik Sentra Niaga.', 'normal', '2025-11-20', 2250000000, 'completed', true, '2025-09-21 10:00:00+07', '20250000-0000-0000-0001-000000000003', '2025-09-20 15:00:00+07', '20250000-0000-0000-0001-000000000003', '2025-09-20 09:00:00+07', '2026-01-15 09:00:00+07'),
  ('20250000-0000-0000-0009-000000000005', 'PR-2026-0001', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000004', '20250000-0000-0000-0005-000000000004', '20250000-0000-0000-0006-000000000004', 'Passenger Lift Tower A', 'Supply and install 4 unit passenger lift termasuk testing commissioning dan permit support.', 'high', '2026-10-10', 5450000000, 'in_procurement', true, '2026-01-11 10:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-01-10 15:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-01-10 09:00:00+07', '2026-05-10 09:00:00+07'),
  ('20250000-0000-0000-0009-000000000006', 'PR-2026-0002', '20250000-0000-0000-0003-000000000002', '20250000-0000-0000-0004-000000000007', '20250000-0000-0000-0005-000000000006', '20250000-0000-0000-0006-000000000006', 'Landscape Final Works for Commercial Plaza', 'Pekerjaan softscape, hardscape, irrigation, dan masa pemeliharaan awal untuk serah terima plaza.', 'normal', '2026-04-20', 1200000000, 'completed', true, '2026-02-16 10:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-02-15 15:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-02-15 09:00:00+07', '2026-04-25 09:00:00+07'),
  ('20250000-0000-0000-0009-000000000007', 'PR-2026-0003', '20250000-0000-0000-0003-000000000003', '20250000-0000-0000-0004-000000000008', '20250000-0000-0000-0005-000000000007', '20250000-0000-0000-0006-000000000007', 'Infrastructure and Drainage Works', 'Pekerjaan jalan kawasan, saluran drainase, ducting utilitas, dan pekerjaan persiapan townhouse.', 'high', '2026-11-30', 8750000000, 'in_procurement', true, '2026-03-06 10:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-03-05 15:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-03-05 09:00:00+07', '2026-05-20 09:00:00+07'),
  ('20250000-0000-0000-0009-000000000008', 'PR-2026-0004', '20250000-0000-0000-0003-000000000003', '20250000-0000-0000-0004-000000000010', '20250000-0000-0000-0005-000000000008', '20250000-0000-0000-0006-000000000008', 'Solar Panel Pilot for Clubhouse', 'Pilot solar panel untuk clubhouse dan sales gallery Serpong Garden Townhouse.', 'normal', '2026-08-01', 1180000000, 'budget_checked', true, '2026-05-11 10:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-05-10 15:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-05-10 09:00:00+07', '2026-05-20 09:00:00+07'),
  ('20250000-0000-0000-0009-000000000009', 'PR-2026-0005', '20250000-0000-0000-0003-000000000003', '20250000-0000-0000-0004-000000000010', '20250000-0000-0000-0005-000000000008', '20250000-0000-0000-0006-000000000008', 'Battery Storage Extension for Clubhouse', 'Permintaan battery storage tambahan 250 kWh untuk memperpanjang backup power clubhouse; ditolak karena melebihi sisa budget paket energi.', 'normal', '2026-09-15', 2400000000, 'rejected', false, '2026-05-13 10:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-05-12 15:00:00+07', '20250000-0000-0000-0001-000000000003', '2026-05-12 09:00:00+07', '2026-05-13 16:00:00+07')
ON CONFLICT (pr_number) DO UPDATE SET
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  priority = EXCLUDED.priority,
  required_date = EXCLUDED.required_date,
  estimated_value = EXCLUDED.estimated_value,
  status = EXCLUDED.status,
  budget_check_passed = EXCLUDED.budget_check_passed,
  budget_check_at = EXCLUDED.budget_check_at,
  submitted_by = EXCLUDED.submitted_by,
  submitted_at = EXCLUDED.submitted_at,
  updated_at = EXCLUDED.updated_at;

INSERT INTO pr_line_items (id, pr_id, item_code, description, specification, quantity, unit, estimated_unit_price, estimated_total, sort_order, created_at)
VALUES
  ('20250000-0000-0000-0010-000000000001', '20250000-0000-0000-0009-000000000001', 'CONC-K300', 'Ready Mix Concrete K-300', 'Slump 12 +/- 2 cm, batching plant radius maksimal 35 km', 1800, 'm3', 930000, 1674000000, 1, '2025-02-10 09:10:00+07'),
  ('20250000-0000-0000-0010-000000000002', '20250000-0000-0000-0009-000000000001', 'CONC-K350', 'Ready Mix Concrete K-350', 'Slump 12 +/- 2 cm untuk area pile cap kritikal', 600, 'm3', 1010000, 606000000, 2, '2025-02-10 09:11:00+07'),
  ('20250000-0000-0000-0010-000000000003', '20250000-0000-0000-0009-000000000002', 'REBAR-D16', 'Besi Beton Ulir D16', 'SNI 2052:2017, panjang 12 m', 9500, 'batang', 132000, 1254000000, 1, '2025-03-05 09:10:00+07'),
  ('20250000-0000-0000-0010-000000000004', '20250000-0000-0000-0009-000000000002', 'REBAR-D19', 'Besi Beton Ulir D19', 'SNI 2052:2017, panjang 12 m', 6800, 'batang', 181000, 1230800000, 2, '2025-03-05 09:11:00+07'),
  ('20250000-0000-0000-0010-000000000005', '20250000-0000-0000-0009-000000000002', 'WIREMESH-M8', 'Wiremesh M8', 'Ukuran 2.1 x 5.4 m, SNI', 1200, 'lembar', 560000, 672000000, 3, '2025-03-05 09:12:00+07'),
  ('20250000-0000-0000-0010-000000000006', '20250000-0000-0000-0009-000000000003', 'MEP-LS', 'Main MEP Works Lump Sum', 'Design-build MEP tower dan podium lengkap', 1, 'lot', 12200000000, 12200000000, 1, '2025-07-14 09:10:00+07'),
  ('20250000-0000-0000-0010-000000000007', '20250000-0000-0000-0009-000000000004', 'TILE-6060', 'Homogeneous Tile 60x60', 'Matte warm grey, PEI 4', 12000, 'm2', 148000, 1776000000, 1, '2025-09-20 09:10:00+07'),
  ('20250000-0000-0000-0010-000000000008', '20250000-0000-0000-0009-000000000004', 'ADHESIVE', 'Tile Adhesive', 'Cement based adhesive untuk area publik', 6000, 'sak', 79000, 474000000, 2, '2025-09-20 09:11:00+07'),
  ('20250000-0000-0000-0010-000000000009', '20250000-0000-0000-0009-000000000005', 'LIFT-1000KG', 'Passenger Lift 1000 kg', '20 stop, speed 2.0 m/s, machine-room-less', 4, 'unit', 1300000000, 5200000000, 1, '2026-01-10 09:10:00+07'),
  ('20250000-0000-0000-0010-000000000010', '20250000-0000-0000-0009-000000000006', 'LAND-LS', 'Landscape Works Lump Sum', 'Softscape, hardscape, irrigation, dan maintenance 3 bulan', 1, 'lot', 1200000000, 1200000000, 1, '2026-02-15 09:10:00+07'),
  ('20250000-0000-0000-0010-000000000011', '20250000-0000-0000-0009-000000000007', 'INFRA-LS', 'Infrastructure Works Lump Sum', 'Jalan kawasan, drainase, utility corridor, dan testing', 1, 'lot', 8750000000, 8750000000, 1, '2026-03-05 09:10:00+07'),
  ('20250000-0000-0000-0010-000000000012', '20250000-0000-0000-0009-000000000008', 'SOLAR-550WP', 'Solar Panel 550Wp', 'Mono PERC termasuk mounting dan inverter', 420, 'panel', 2400000, 1008000000, 1, '2026-05-10 09:10:00+07'),
  ('20250000-0000-0000-0010-000000000013', '20250000-0000-0000-0009-000000000008', 'SOLAR-INST', 'Installation and Commissioning', 'Instalasi, testing, commissioning, dan training operator', 1, 'lot', 172000000, 172000000, 2, '2026-05-10 09:11:00+07'),
  ('20250000-0000-0000-0010-000000000014', '20250000-0000-0000-0009-000000000009', 'BESS-250KWH', 'Battery Energy Storage System 250 kWh', 'Lithium battery rack, PCS, EMS, fire suppression, installation, testing, and warranty 5 tahun', 1, 'unit', 2400000000, 2400000000, 1, '2026-05-12 09:10:00+07')
ON CONFLICT (id) DO UPDATE SET
  description = EXCLUDED.description,
  specification = EXCLUDED.specification,
  quantity = EXCLUDED.quantity,
  unit = EXCLUDED.unit,
  estimated_unit_price = EXCLUDED.estimated_unit_price,
  estimated_total = EXCLUDED.estimated_total,
  sort_order = EXCLUDED.sort_order;

INSERT INTO rfqs (
  id, rfq_number, project_id, wbs_id, cost_code_id, package_id, pr_id, title, level,
  procurement_route, scope_of_work, submission_deadline, bid_validity_days, payment_terms,
  evaluation_method, technical_weight, commercial_weight, clarification_deadline,
  sealed_bidding, bid_opening_time, status, direct_appointment_justification,
  min_vendors_required, created_by, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0011-000000000001', 'RFQ-2025-0001', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000002', '20250000-0000-0000-0005-000000000001', '20250000-0000-0000-0008-000000000001', '20250000-0000-0000-0009-000000000001', 'RFQ Ready Mix Concrete Tower A', 2, 'competitive_rfq', 'Supply ready mix concrete K-300 and K-350 including delivery schedule coordination, slump test, and delivery ticket documentation.', '2025-02-24 17:00:00+07', 60, 'Net 30 setelah GRN dan invoice lengkap', 'weighted_score', 30, 70, '2025-02-18 17:00:00+07', false, '2025-02-25 09:00:00+07', 'awarded', null, 3, '20250000-0000-0000-0001-000000000002', '2025-02-12 09:00:00+07', '2025-03-03 09:00:00+07'),
  ('20250000-0000-0000-0011-000000000002', 'RFQ-2025-0002', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000002', '20250000-0000-0000-0005-000000000002', '20250000-0000-0000-0008-000000000002', '20250000-0000-0000-0009-000000000002', 'RFQ Reinforcement Steel Tower A', 2, 'competitive_rfq', 'Supply reinforcement steel and wiremesh with mill certificate, delivery staging, and unloading support.', '2025-03-18 17:00:00+07', 60, 'Net 30 setelah GRN dan invoice lengkap', 'lowest_evaluated_cost', 25, 75, '2025-03-12 17:00:00+07', false, '2025-03-19 09:00:00+07', 'awarded', null, 3, '20250000-0000-0000-0001-000000000002', '2025-03-07 09:00:00+07', '2025-04-01 09:00:00+07'),
  ('20250000-0000-0000-0011-000000000003', 'RFQ-2025-0003', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000003', '20250000-0000-0000-0005-000000000003', '20250000-0000-0000-0008-000000000003', '20250000-0000-0000-0009-000000000003', 'Two Envelope Tender Main MEP Tower A', 4, 'two_envelope_tender', 'Design-build main MEP works including electrical, plumbing, fire fighting, HVAC, testing commissioning, permit support, and as-built documentation.', '2025-08-15 17:00:00+07', 90, 'Progress payment monthly after QS verification', 'technical_commercial_weighted', 60, 40, '2025-08-01 17:00:00+07', true, '2025-08-18 10:00:00+07', 'awarded', null, 3, '20250000-0000-0000-0001-000000000001', '2025-07-20 09:00:00+07', '2025-09-10 09:00:00+07'),
  ('20250000-0000-0000-0011-000000000004', 'RFQ-2025-0004', '20250000-0000-0000-0003-000000000002', '20250000-0000-0000-0004-000000000006', '20250000-0000-0000-0005-000000000005', '20250000-0000-0000-0008-000000000005', '20250000-0000-0000-0009-000000000004', 'RFQ Homogeneous Tile Sentra Niaga', 1, 'simple_rfq', 'Supply homogeneous tile, adhesive, and grout for commercial block public area.', '2025-09-30 17:00:00+07', 45, 'Net 30', 'lowest_price', 20, 80, '2025-09-25 17:00:00+07', false, '2025-10-01 09:00:00+07', 'awarded', null, 2, '20250000-0000-0000-0001-000000000002', '2025-09-22 09:00:00+07', '2025-10-08 09:00:00+07'),
  ('20250000-0000-0000-0011-000000000005', 'RFQ-2026-0001', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0004-000000000004', '20250000-0000-0000-0005-000000000004', '20250000-0000-0000-0008-000000000004', '20250000-0000-0000-0009-000000000005', 'Formal Tender Passenger Lift Tower A', 4, 'formal_tender', 'Supply, install, testing commissioning, and maintenance support for four passenger lift units.', '2026-02-10 17:00:00+07', 90, 'Milestone payment with retention 5%', 'technical_commercial_weighted', 50, 50, '2026-02-03 17:00:00+07', true, '2026-02-12 10:00:00+07', 'awarded', null, 3, '20250000-0000-0000-0001-000000000001', '2026-01-20 09:00:00+07', '2026-03-05 09:00:00+07'),
  ('20250000-0000-0000-0011-000000000006', 'RFQ-2026-0002', '20250000-0000-0000-0003-000000000002', '20250000-0000-0000-0004-000000000007', '20250000-0000-0000-0005-000000000006', '20250000-0000-0000-0008-000000000006', '20250000-0000-0000-0009-000000000006', 'Direct Appointment Landscape Final Works', 2, 'direct_appointment', 'Final landscape works by prior site contractor to preserve design continuity before handover.', '2026-02-28 17:00:00+07', 45, 'Net 30 after monthly progress', 'single_source_justification', 40, 60, '2026-02-24 17:00:00+07', false, '2026-03-01 09:00:00+07', 'awarded', 'Vendor telah mengerjakan paket landscape tahap 1 dan memegang nursery spesifikasi desain; pergantian vendor berisiko keterlambatan handover.', 1, '20250000-0000-0000-0001-000000000001', '2026-02-20 09:00:00+07', '2026-03-08 09:00:00+07'),
  ('20250000-0000-0000-0011-000000000007', 'RFQ-2026-0003', '20250000-0000-0000-0003-000000000003', '20250000-0000-0000-0004-000000000008', '20250000-0000-0000-0005-000000000007', '20250000-0000-0000-0008-000000000007', '20250000-0000-0000-0009-000000000007', 'Formal Tender Infrastructure Serpong Garden', 4, 'formal_tender', 'Infrastructure works for road, drainage, utility corridor, and testing for townhouse development.', '2026-03-28 17:00:00+07', 90, 'Progress payment monthly after QS verification', 'technical_commercial_weighted', 55, 45, '2026-03-18 17:00:00+07', true, '2026-03-30 10:00:00+07', 'evaluation', null, 3, '20250000-0000-0000-0001-000000000001', '2026-03-10 09:00:00+07', '2026-05-20 09:00:00+07'),
  ('20250000-0000-0000-0011-000000000008', 'RFQ-2026-0004', '20250000-0000-0000-0003-000000000003', '20250000-0000-0000-0004-000000000010', '20250000-0000-0000-0005-000000000008', '20250000-0000-0000-0008-000000000008', '20250000-0000-0000-0009-000000000008', 'RFQ Solar Panel Pilot Clubhouse', 2, 'competitive_rfq', 'Solar panel pilot package for clubhouse and sales gallery including inverter, mounting, cabling, testing, and training.', '2026-06-05 17:00:00+07', 60, 'Net 30 after commissioning', 'weighted_score', 45, 55, '2026-05-28 17:00:00+07', false, '2026-06-08 10:00:00+07', 'published', null, 2, '20250000-0000-0000-0001-000000000002', '2026-05-20 09:00:00+07', '2026-05-20 09:00:00+07')
ON CONFLICT (rfq_number) DO UPDATE SET
  title = EXCLUDED.title,
  procurement_route = EXCLUDED.procurement_route,
  scope_of_work = EXCLUDED.scope_of_work,
  submission_deadline = EXCLUDED.submission_deadline,
  bid_validity_days = EXCLUDED.bid_validity_days,
  payment_terms = EXCLUDED.payment_terms,
  evaluation_method = EXCLUDED.evaluation_method,
  technical_weight = EXCLUDED.technical_weight,
  commercial_weight = EXCLUDED.commercial_weight,
  clarification_deadline = EXCLUDED.clarification_deadline,
  sealed_bidding = EXCLUDED.sealed_bidding,
  bid_opening_time = EXCLUDED.bid_opening_time,
  status = EXCLUDED.status,
  direct_appointment_justification = EXCLUDED.direct_appointment_justification,
  min_vendors_required = EXCLUDED.min_vendors_required,
  updated_at = EXCLUDED.updated_at;

INSERT INTO rfq_items (id, rfq_id, item_code, description, category, specification, quantity, unit, required_delivery_date, location, inclusions, exclusions, sort_order, created_at)
VALUES
  ('20250000-0000-0000-0012-000000000001', '20250000-0000-0000-0011-000000000001', 'CONC-K300', 'Ready Mix Concrete K-300', 'Concrete', 'Slump 12 +/- 2 cm', 1800, 'm3', '2025-03-20', 'Emerald Residence Tower A', 'Delivery ticket, slump test, cylinder sample', 'Concrete pump rental', 1, '2025-02-12 09:10:00+07'),
  ('20250000-0000-0000-0012-000000000002', '20250000-0000-0000-0011-000000000001', 'CONC-K350', 'Ready Mix Concrete K-350', 'Concrete', 'Slump 12 +/- 2 cm', 600, 'm3', '2025-03-25', 'Emerald Residence Tower A', 'Delivery ticket, slump test, cylinder sample', 'Concrete pump rental', 2, '2025-02-12 09:11:00+07'),
  ('20250000-0000-0000-0012-000000000003', '20250000-0000-0000-0011-000000000002', 'REBAR-D16', 'Besi Beton Ulir D16', 'Steel', 'SNI 2052:2017', 9500, 'batang', '2025-04-20', 'Emerald Residence Tower A', 'Mill certificate and delivery staging', 'Unloading crane', 1, '2025-03-07 09:10:00+07'),
  ('20250000-0000-0000-0012-000000000004', '20250000-0000-0000-0011-000000000002', 'REBAR-D19', 'Besi Beton Ulir D19', 'Steel', 'SNI 2052:2017', 6800, 'batang', '2025-04-20', 'Emerald Residence Tower A', 'Mill certificate and delivery staging', 'Unloading crane', 2, '2025-03-07 09:11:00+07'),
  ('20250000-0000-0000-0012-000000000005', '20250000-0000-0000-0011-000000000002', 'WIREMESH-M8', 'Wiremesh M8', 'Steel', 'SNI, size 2.1 x 5.4 m', 1200, 'lembar', '2025-04-25', 'Emerald Residence Tower A', 'Mill certificate and delivery staging', 'Unloading crane', 3, '2025-03-07 09:12:00+07'),
  ('20250000-0000-0000-0012-000000000006', '20250000-0000-0000-0011-000000000003', 'MEP-LS', 'Main MEP Works Lump Sum', 'MEP', 'Design-build full MEP system', 1, 'lot', '2026-07-15', 'Emerald Residence Tower A', 'Design, shop drawing, installation, testing commissioning', 'PLN connection fee', 1, '2025-07-20 09:10:00+07'),
  ('20250000-0000-0000-0012-000000000007', '20250000-0000-0000-0011-000000000004', 'TILE-6060', 'Homogeneous Tile 60x60', 'Finishing', 'PEI 4 matte warm grey', 12000, 'm2', '2025-11-20', 'Sentra Niaga Bekasi', 'Delivery palletized', 'Installation labor', 1, '2025-09-22 09:10:00+07'),
  ('20250000-0000-0000-0012-000000000008', '20250000-0000-0000-0011-000000000004', 'ADHESIVE', 'Tile Adhesive', 'Finishing', 'Cement based adhesive', 6000, 'sak', '2025-11-20', 'Sentra Niaga Bekasi', 'Delivery palletized', 'Installation labor', 2, '2025-09-22 09:11:00+07'),
  ('20250000-0000-0000-0012-000000000009', '20250000-0000-0000-0011-000000000005', 'LIFT-1000KG', 'Passenger Lift 1000kg', 'Lift', '20 stop, speed 2.0 m/s', 4, 'unit', '2026-10-10', 'Emerald Residence Tower A', 'Supply, install, T&C, maintenance 12 months', 'Civil opening rectification', 1, '2026-01-20 09:10:00+07'),
  ('20250000-0000-0000-0012-000000000010', '20250000-0000-0000-0011-000000000006', 'LAND-LS', 'Landscape Works Lump Sum', 'Landscape', 'Softscape, hardscape, irrigation', 1, 'lot', '2026-04-20', 'Sentra Niaga Bekasi', 'Maintenance 3 months', 'Tenant signage', 1, '2026-02-20 09:10:00+07'),
  ('20250000-0000-0000-0012-000000000011', '20250000-0000-0000-0011-000000000007', 'INFRA-LS', 'Infrastructure Works Lump Sum', 'Infrastructure', 'Road, drainage, utility corridor', 1, 'lot', '2026-11-30', 'Serpong Garden Townhouse', 'Testing and as-built drawing', 'PLN main connection', 1, '2026-03-10 09:10:00+07'),
  ('20250000-0000-0000-0012-000000000012', '20250000-0000-0000-0011-000000000008', 'SOLAR-550WP', 'Solar Panel 550Wp', 'Solar', 'Mono PERC 550Wp with mounting and inverter', 420, 'panel', '2026-08-01', 'Serpong Garden Clubhouse', 'Installation, T&C, training', 'Net metering permit fee', 1, '2026-05-20 09:10:00+07')
ON CONFLICT (id) DO UPDATE SET
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  specification = EXCLUDED.specification,
  quantity = EXCLUDED.quantity,
  unit = EXCLUDED.unit,
  required_delivery_date = EXCLUDED.required_delivery_date,
  location = EXCLUDED.location,
  inclusions = EXCLUDED.inclusions,
  exclusions = EXCLUDED.exclusions,
  sort_order = EXCLUDED.sort_order;

WITH invitations(id, rfq_id, vendor_id, invited_at, acknowledged_at, status) AS (
  VALUES
    ('20250000-0000-0000-0013-000000000001'::uuid, '20250000-0000-0000-0011-000000000001'::uuid, '20250000-0000-0000-0002-000000000001'::uuid, '2025-02-12 10:00:00+07'::timestamptz, '2025-02-12 11:30:00+07'::timestamptz, 'submitted'),
    ('20250000-0000-0000-0013-000000000002'::uuid, '20250000-0000-0000-0011-000000000001'::uuid, (SELECT id FROM vendors WHERE vendor_name = 'PT Semen Nusantara' LIMIT 1), '2025-02-12 10:05:00+07', '2025-02-13 09:30:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000003'::uuid, '20250000-0000-0000-0011-000000000002'::uuid, '20250000-0000-0000-0002-000000000002'::uuid, '2025-03-07 10:00:00+07', '2025-03-07 11:30:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000004'::uuid, '20250000-0000-0000-0011-000000000002'::uuid, (SELECT id FROM vendors WHERE vendor_name = 'PT Baja Konstruksi Indonesia' LIMIT 1), '2025-03-07 10:05:00+07', '2025-03-08 09:00:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000005'::uuid, '20250000-0000-0000-0011-000000000003'::uuid, '20250000-0000-0000-0002-000000000003'::uuid, '2025-07-20 10:00:00+07', '2025-07-21 09:00:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000006'::uuid, '20250000-0000-0000-0011-000000000003'::uuid, (SELECT id FROM vendors WHERE vendor_name = 'CV Mitra Elektrik' LIMIT 1), '2025-07-20 10:05:00+07', '2025-07-22 09:00:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000007'::uuid, '20250000-0000-0000-0011-000000000004'::uuid, '20250000-0000-0000-0002-000000000005'::uuid, '2025-09-22 10:00:00+07', '2025-09-22 13:00:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000008'::uuid, '20250000-0000-0000-0011-000000000004'::uuid, (SELECT id FROM vendors WHERE vendor_name = 'PT Aluminium Perkasa' LIMIT 1), '2025-09-22 10:05:00+07', '2025-09-23 09:00:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000009'::uuid, '20250000-0000-0000-0011-000000000005'::uuid, '20250000-0000-0000-0002-000000000004'::uuid, '2026-01-20 10:00:00+07', '2026-01-21 09:00:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000010'::uuid, '20250000-0000-0000-0011-000000000006'::uuid, '20250000-0000-0000-0002-000000000006'::uuid, '2026-02-20 10:00:00+07', '2026-02-20 11:00:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000011'::uuid, '20250000-0000-0000-0011-000000000007'::uuid, '20250000-0000-0000-0002-000000000003'::uuid, '2026-03-10 10:00:00+07', '2026-03-11 09:00:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000012'::uuid, '20250000-0000-0000-0011-000000000007'::uuid, (SELECT id FROM vendors WHERE vendor_name = 'PT Pipa Jaya Mandiri' LIMIT 1), '2026-03-10 10:05:00+07', '2026-03-12 09:00:00+07', 'submitted'),
    ('20250000-0000-0000-0013-000000000013'::uuid, '20250000-0000-0000-0011-000000000008'::uuid, '20250000-0000-0000-0002-000000000007'::uuid, '2026-05-20 10:00:00+07', '2026-05-21 09:00:00+07', 'acknowledged')
)
INSERT INTO rfq_vendors (id, rfq_id, vendor_id, invited_at, acknowledged_at, status)
SELECT id, rfq_id, vendor_id, invited_at, acknowledged_at, status
FROM invitations
WHERE vendor_id IS NOT NULL
ON CONFLICT (rfq_id, vendor_id) DO UPDATE SET
  invited_at = EXCLUDED.invited_at,
  acknowledged_at = EXCLUDED.acknowledged_at,
  status = EXCLUDED.status;

INSERT INTO rfq_clarifications (id, rfq_id, vendor_id, question, answer, visibility, answered_by, answered_at, created_at)
VALUES
  ('20250000-0000-0000-0013-000000000101', '20250000-0000-0000-0011-000000000001', '20250000-0000-0000-0002-000000000001', 'Apakah jadwal cor dapat dilakukan malam hari untuk area basement?', 'Bisa, selama vendor menyediakan surat jalan dan koordinasi akses site H-1.', 'shared', '20250000-0000-0000-0001-000000000002', '2025-02-17 14:00:00+07', '2025-02-15 10:00:00+07'),
  ('20250000-0000-0000-0013-000000000102', '20250000-0000-0000-0011-000000000003', '20250000-0000-0000-0002-000000000003', 'Mohon konfirmasi apakah desain fire fighting mengikuti NFPA atau SNI saja.', 'Baseline menggunakan SNI dan Permen PUPR, dengan referensi NFPA untuk area basement.', 'shared', '20250000-0000-0000-0001-000000000006', '2025-07-29 15:00:00+07', '2025-07-25 11:00:00+07'),
  ('20250000-0000-0000-0013-000000000103', '20250000-0000-0000-0011-000000000005', '20250000-0000-0000-0002-000000000004', 'Apakah shaft readiness menjadi tanggung jawab pemberi kerja?', 'Pemberi kerja menyediakan opening sesuai shop drawing approved; rectification minor termasuk koordinasi bersama.', 'shared', '20250000-0000-0000-0001-000000000001', '2026-02-01 10:00:00+07', '2026-01-28 10:30:00+07')
ON CONFLICT (id) DO UPDATE SET
  question = EXCLUDED.question,
  answer = EXCLUDED.answer,
  visibility = EXCLUDED.visibility,
  answered_by = EXCLUDED.answered_by,
  answered_at = EXCLUDED.answered_at;

INSERT INTO rfq_addendums (id, rfq_id, title, content, extend_deadline, issued_by, created_at)
VALUES
  ('20250000-0000-0000-0013-000000000201', '20250000-0000-0000-0011-000000000003', 'Addendum 01 - Updated MEP Single Line Diagram', 'Revisi single line diagram dan penegasan scope panel LVMDP masuk dalam harga lumpsum.', '2025-08-18 17:00:00+07', '20250000-0000-0000-0001-000000000001', '2025-08-03 09:00:00+07'),
  ('20250000-0000-0000-0013-000000000202', '20250000-0000-0000-0011-000000000007', 'Addendum 01 - Drainage Outlet Tie-In', 'Menambahkan detail tie-in outlet drainase ke saluran kota dan persyaratan uji alir.', '2026-03-30 17:00:00+07', '20250000-0000-0000-0001-000000000001', '2026-03-18 09:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title,
  content = EXCLUDED.content,
  extend_deadline = EXCLUDED.extend_deadline;

INSERT INTO rfq_fewer_vendors_overrides (id, rfq_id, justification, status, requested_by, approved_by, approved_at, created_at)
VALUES
  ('20250000-0000-0000-0013-000000000301', '20250000-0000-0000-0011-000000000006', 'Direct appointment landscape disetujui karena vendor sebelumnya memegang desain nursery dan jadwal handover plaza sudah terkunci.', 'approved', '20250000-0000-0000-0001-000000000001', '20250000-0000-0000-0001-000000000007', '2026-02-22 16:00:00+07', '2026-02-20 11:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  justification = EXCLUDED.justification,
  status = EXCLUDED.status,
  approved_by = EXCLUDED.approved_by,
  approved_at = EXCLUDED.approved_at;

WITH bid_seed(id, rfq_id, vendor_id, submission_reference, total_price, discount_percentage, tax_amount, delivery_days, payment_terms, warranty_months, validity_days, status, submitted_by, submitted_at, locked_at, created_at) AS (
  VALUES
    ('20250000-0000-0000-0014-000000000001'::uuid, '20250000-0000-0000-0011-000000000001'::uuid, '20250000-0000-0000-0002-000000000001'::uuid, 'BID-2025-0001', 2226000000, 1.50, 244860000, 20, 'Net 30', 3, 60, 'locked', '20250000-0000-0000-0001-000000000021'::uuid, '2025-02-23 15:10:00+07'::timestamptz, '2025-02-25 09:05:00+07'::timestamptz, '2025-02-20 09:00:00+07'::timestamptz),
    ('20250000-0000-0000-0014-000000000002'::uuid, '20250000-0000-0000-0011-000000000001'::uuid, (SELECT id FROM vendors WHERE vendor_name = 'PT Semen Nusantara' LIMIT 1), 'BID-2025-0002', 2318000000, 0.50, 254980000, 22, 'Net 30', 3, 60, 'locked', null, '2025-02-24 12:00:00+07', '2025-02-25 09:06:00+07', '2025-02-21 09:00:00+07'),
    ('20250000-0000-0000-0014-000000000003'::uuid, '20250000-0000-0000-0011-000000000002'::uuid, '20250000-0000-0000-0002-000000000002'::uuid, 'BID-2025-0003', 3055600000, 2.00, 336116000, 30, 'Net 30', 6, 60, 'locked', '20250000-0000-0000-0001-000000000022', '2025-03-17 15:10:00+07', '2025-03-19 09:05:00+07', '2025-03-14 09:00:00+07'),
    ('20250000-0000-0000-0014-000000000004'::uuid, '20250000-0000-0000-0011-000000000002'::uuid, (SELECT id FROM vendors WHERE vendor_name = 'PT Baja Konstruksi Indonesia' LIMIT 1), 'BID-2025-0004', 3123000000, 1.00, 343530000, 28, 'Net 30', 6, 60, 'locked', null, '2025-03-18 10:30:00+07', '2025-03-19 09:06:00+07', '2025-03-15 09:00:00+07'),
    ('20250000-0000-0000-0014-000000000005'::uuid, '20250000-0000-0000-0011-000000000003'::uuid, '20250000-0000-0000-0002-000000000003'::uuid, 'BID-2025-0005', 12150000000, 0.75, 1336500000, 300, 'Monthly progress', 12, 90, 'locked', '20250000-0000-0000-0001-000000000023', '2025-08-15 13:10:00+07', '2025-08-18 10:05:00+07', '2025-08-05 09:00:00+07'),
    ('20250000-0000-0000-0014-000000000006'::uuid, '20250000-0000-0000-0011-000000000004'::uuid, '20250000-0000-0000-0002-000000000005'::uuid, 'BID-2025-0006', 2208000000, 1.00, 242880000, 25, 'Net 30', 3, 45, 'locked', '20250000-0000-0000-0001-000000000025', '2025-09-29 15:10:00+07', '2025-10-01 09:05:00+07', '2025-09-25 09:00:00+07'),
    ('20250000-0000-0000-0014-000000000007'::uuid, '20250000-0000-0000-0011-000000000005'::uuid, '20250000-0000-0000-0002-000000000004'::uuid, 'BID-2026-0001', 5250000000, 0.00, 577500000, 210, 'Milestone payment', 12, 90, 'locked', '20250000-0000-0000-0001-000000000024', '2026-02-10 14:00:00+07', '2026-02-12 10:05:00+07', '2026-02-01 09:00:00+07'),
    ('20250000-0000-0000-0014-000000000008'::uuid, '20250000-0000-0000-0011-000000000006'::uuid, '20250000-0000-0000-0002-000000000006'::uuid, 'BID-2026-0002', 1150000000, 0.00, 126500000, 45, 'Monthly progress', 3, 45, 'locked', '20250000-0000-0000-0001-000000000026', '2026-02-27 14:00:00+07', '2026-03-01 09:05:00+07', '2026-02-23 09:00:00+07'),
    ('20250000-0000-0000-0014-000000000009'::uuid, '20250000-0000-0000-0011-000000000007'::uuid, '20250000-0000-0000-0002-000000000003'::uuid, 'BID-2026-0003', 8700000000, 0.50, 957000000, 240, 'Monthly progress', 12, 90, 'submitted', '20250000-0000-0000-0001-000000000023', '2026-03-28 15:00:00+07', null, '2026-03-20 09:00:00+07')
)
INSERT INTO bids (
  id, rfq_id, vendor_id, submission_reference, revision_number, technical_response,
  commercial_response, total_price, discount_percentage, tax_amount, delivery_days,
  payment_terms, warranty_months, validity_days, deviation_statement, status,
  submitted_by, submitted_at, locked_at, created_at, updated_at
)
SELECT
  id, rfq_id, vendor_id, submission_reference, 1,
  'Technical proposal submitted with project method statement, manpower plan, QA/QC plan, and HSE plan.',
  'Commercial proposal submitted with unit price breakdown and payment schedule.',
  total_price, discount_percentage, tax_amount, delivery_days, payment_terms,
  warranty_months, validity_days,
  CASE WHEN submission_reference = 'BID-2025-0002' THEN 'Minor deviation on delivery lead time, still acceptable with staging.' ELSE 'No material deviation.' END,
  status, submitted_by, submitted_at, locked_at, created_at, created_at
FROM bid_seed
WHERE vendor_id IS NOT NULL
ON CONFLICT (submission_reference) DO UPDATE SET
  technical_response = EXCLUDED.technical_response,
  commercial_response = EXCLUDED.commercial_response,
  total_price = EXCLUDED.total_price,
  discount_percentage = EXCLUDED.discount_percentage,
  tax_amount = EXCLUDED.tax_amount,
  delivery_days = EXCLUDED.delivery_days,
  payment_terms = EXCLUDED.payment_terms,
  warranty_months = EXCLUDED.warranty_months,
  validity_days = EXCLUDED.validity_days,
  deviation_statement = EXCLUDED.deviation_statement,
  status = EXCLUDED.status,
  submitted_by = EXCLUDED.submitted_by,
  submitted_at = EXCLUDED.submitted_at,
  locked_at = EXCLUDED.locked_at,
  updated_at = EXCLUDED.updated_at;

INSERT INTO bid_items (id, bid_id, rfq_item_id, unit_price, quantity, total_price, notes, created_at)
VALUES
  ('20250000-0000-0000-0015-000000000001', '20250000-0000-0000-0014-000000000001', '20250000-0000-0000-0012-000000000001', 910000, 1800, 1638000000, 'Harga termasuk delivery site.', '2025-02-23 15:10:00+07'),
  ('20250000-0000-0000-0015-000000000002', '20250000-0000-0000-0014-000000000001', '20250000-0000-0000-0012-000000000002', 980000, 600, 588000000, 'Harga termasuk delivery site.', '2025-02-23 15:10:00+07'),
  ('20250000-0000-0000-0015-000000000005', '20250000-0000-0000-0014-000000000003', '20250000-0000-0000-0012-000000000003', 128000, 9500, 1216000000, 'Mill certificate included.', '2025-03-17 15:10:00+07'),
  ('20250000-0000-0000-0015-000000000006', '20250000-0000-0000-0014-000000000003', '20250000-0000-0000-0012-000000000004', 177000, 6800, 1203600000, 'Mill certificate included.', '2025-03-17 15:10:00+07'),
  ('20250000-0000-0000-0015-000000000007', '20250000-0000-0000-0014-000000000003', '20250000-0000-0000-0012-000000000005', 530000, 1200, 636000000, 'Mill certificate included.', '2025-03-17 15:10:00+07'),
  ('20250000-0000-0000-0015-000000000008', '20250000-0000-0000-0014-000000000005', '20250000-0000-0000-0012-000000000006', 12150000000, 1, 12150000000, 'Includes testing commissioning and as-built documents.', '2025-08-15 13:10:00+07'),
  ('20250000-0000-0000-0015-000000000009', '20250000-0000-0000-0014-000000000006', '20250000-0000-0000-0012-000000000007', 145000, 12000, 1740000000, 'Palletized delivery.', '2025-09-29 15:10:00+07'),
  ('20250000-0000-0000-0015-000000000010', '20250000-0000-0000-0014-000000000006', '20250000-0000-0000-0012-000000000008', 78000, 6000, 468000000, 'Palletized delivery.', '2025-09-29 15:10:00+07'),
  ('20250000-0000-0000-0015-000000000011', '20250000-0000-0000-0014-000000000007', '20250000-0000-0000-0012-000000000009', 1312500000, 4, 5250000000, 'Includes maintenance 12 months.', '2026-02-10 14:00:00+07'),
  ('20250000-0000-0000-0015-000000000012', '20250000-0000-0000-0014-000000000008', '20250000-0000-0000-0012-000000000010', 1150000000, 1, 1150000000, 'Includes maintenance 3 months.', '2026-02-27 14:00:00+07'),
  ('20250000-0000-0000-0015-000000000013', '20250000-0000-0000-0014-000000000009', '20250000-0000-0000-0012-000000000011', 8700000000, 1, 8700000000, 'Includes as-built drawing and flow test.', '2026-03-28 15:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  unit_price = EXCLUDED.unit_price,
  quantity = EXCLUDED.quantity,
  total_price = EXCLUDED.total_price,
  notes = EXCLUDED.notes;

INSERT INTO bid_revisions (id, bid_id, revision_number, action, submitted_by, submitted_at, snapshot)
SELECT
  ('20250000-0000-0000-0015-' || lpad((100 + row_number() OVER (ORDER BY b.submission_reference))::text, 12, '0'))::uuid,
  b.id,
  b.revision_number,
  'submitted',
  COALESCE(b.submitted_by, '20250000-0000-0000-0001-000000000002'::uuid),
  COALESCE(b.submitted_at, b.created_at),
  jsonb_build_object(
    'submission_reference', b.submission_reference,
    'total_price', b.total_price,
    'status', b.status,
    'seeded', true
  )
FROM bids b
WHERE b.submission_reference LIKE 'BID-2025-%' OR b.submission_reference LIKE 'BID-2026-%'
ON CONFLICT (id) DO UPDATE SET
  snapshot = EXCLUDED.snapshot,
  submitted_at = EXCLUDED.submitted_at;

INSERT INTO evaluations (id, rfq_id, bid_id, evaluator_id, eval_type, status, submitted_at, created_at)
VALUES
  ('20250000-0000-0000-0016-000000000001', '20250000-0000-0000-0011-000000000001', '20250000-0000-0000-0014-000000000001', '20250000-0000-0000-0001-000000000006', 'technical', 'submitted', '2025-02-26 13:00:00+07', '2025-02-25 10:00:00+07'),
  ('20250000-0000-0000-0016-000000000002', '20250000-0000-0000-0011-000000000001', '20250000-0000-0000-0014-000000000001', '20250000-0000-0000-0001-000000000005', 'commercial', 'submitted', '2025-02-26 15:00:00+07', '2025-02-25 10:10:00+07'),
  ('20250000-0000-0000-0016-000000000003', '20250000-0000-0000-0011-000000000002', '20250000-0000-0000-0014-000000000003', '20250000-0000-0000-0001-000000000006', 'technical', 'submitted', '2025-03-20 13:00:00+07', '2025-03-19 10:00:00+07'),
  ('20250000-0000-0000-0016-000000000004', '20250000-0000-0000-0011-000000000002', '20250000-0000-0000-0014-000000000003', '20250000-0000-0000-0001-000000000005', 'commercial', 'submitted', '2025-03-20 15:00:00+07', '2025-03-19 10:10:00+07'),
  ('20250000-0000-0000-0016-000000000005', '20250000-0000-0000-0011-000000000003', '20250000-0000-0000-0014-000000000005', '20250000-0000-0000-0001-000000000006', 'technical', 'submitted', '2025-08-22 13:00:00+07', '2025-08-18 11:00:00+07'),
  ('20250000-0000-0000-0016-000000000006', '20250000-0000-0000-0011-000000000003', '20250000-0000-0000-0014-000000000005', '20250000-0000-0000-0001-000000000005', 'commercial', 'submitted', '2025-08-23 15:00:00+07', '2025-08-18 11:10:00+07'),
  ('20250000-0000-0000-0016-000000000007', '20250000-0000-0000-0011-000000000005', '20250000-0000-0000-0014-000000000007', '20250000-0000-0000-0001-000000000006', 'technical', 'submitted', '2026-02-15 13:00:00+07', '2026-02-12 11:00:00+07'),
  ('20250000-0000-0000-0016-000000000008', '20250000-0000-0000-0011-000000000005', '20250000-0000-0000-0014-000000000007', '20250000-0000-0000-0001-000000000005', 'commercial', 'submitted', '2026-02-15 15:00:00+07', '2026-02-12 11:10:00+07'),
  ('20250000-0000-0000-0016-000000000009', '20250000-0000-0000-0011-000000000007', '20250000-0000-0000-0014-000000000009', '20250000-0000-0000-0001-000000000006', 'technical', 'in_progress', null, '2026-03-30 11:00:00+07')
ON CONFLICT (rfq_id, bid_id, evaluator_id, eval_type) DO UPDATE SET
  status = EXCLUDED.status,
  submitted_at = EXCLUDED.submitted_at;

INSERT INTO eval_scores (id, evaluation_id, parameter, score, remarks)
VALUES
  ('20250000-0000-0000-0017-000000000001', '20250000-0000-0000-0016-000000000001', 'Delivery Method', 88, 'Fleet and batching capacity adequate.'),
  ('20250000-0000-0000-0017-000000000002', '20250000-0000-0000-0016-000000000001', 'Quality Control', 90, 'QC procedure and test plan complete.'),
  ('20250000-0000-0000-0017-000000000003', '20250000-0000-0000-0016-000000000002', 'Price Competitiveness', 92, 'Lowest evaluated compliant bid.'),
  ('20250000-0000-0000-0017-000000000004', '20250000-0000-0000-0016-000000000003', 'Mill Certificate Traceability', 91, 'Good document control.'),
  ('20250000-0000-0000-0017-000000000005', '20250000-0000-0000-0016-000000000004', 'Commercial Compliance', 89, 'Payment terms acceptable.'),
  ('20250000-0000-0000-0017-000000000006', '20250000-0000-0000-0016-000000000005', 'Technical Methodology', 86, 'Clear sequencing and interface matrix.'),
  ('20250000-0000-0000-0017-000000000007', '20250000-0000-0000-0016-000000000005', 'HSE Plan', 84, 'HSE staffing acceptable with minor improvement request.'),
  ('20250000-0000-0000-0017-000000000008', '20250000-0000-0000-0016-000000000006', 'Commercial Score', 88, 'Best value after normalization.'),
  ('20250000-0000-0000-0017-000000000009', '20250000-0000-0000-0016-000000000007', 'Technical Compliance', 85, 'Lift specification complies with tender baseline.'),
  ('20250000-0000-0000-0017-000000000010', '20250000-0000-0000-0016-000000000008', 'Commercial Score', 82, 'Within approved budget.'),
  ('20250000-0000-0000-0017-000000000011', '20250000-0000-0000-0016-000000000009', 'Method Statement', 76, 'Evaluation still in progress; drainage tie-in detail under review.')
ON CONFLICT (evaluation_id, parameter) DO UPDATE SET
  score = EXCLUDED.score,
  remarks = EXCLUDED.remarks;

INSERT INTO normalization_adjustments (id, rfq_id, bid_id, category, description, amount, justification, created_by, created_at)
VALUES
  ('20250000-0000-0000-0018-000000000002', '20250000-0000-0000-0011-000000000003', '20250000-0000-0000-0014-000000000005', 'scope', 'Adjustment for included as-built drawing and additional commissioning support.', -125000000, 'Penyesuaian nilai dibuat karena scope vendor sudah memasukkan dukungan commissioning tambahan yang mengurangi biaya owner.', '20250000-0000-0000-0001-000000000005', '2025-08-23 10:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  category = EXCLUDED.category,
  description = EXCLUDED.description,
  amount = EXCLUDED.amount,
  justification = EXCLUDED.justification;

INSERT INTO approval_matrix (id, object_type, min_value, max_value, risk_level, procurement_route, project_id, is_active, created_at)
VALUES
  ('20250000-0000-0000-0019-000000000001', 'purchase_request', 0, 5000000000, null, null, null, true, '2025-01-04 09:00:00+07'),
  ('20250000-0000-0000-0019-000000000002', 'purchase_request', 5000000000, null, null, null, null, true, '2025-01-04 09:10:00+07'),
  ('20250000-0000-0000-0019-000000000003', 'rfq_award', 0, null, null, null, null, true, '2025-01-04 09:20:00+07'),
  ('20250000-0000-0000-0019-000000000004', 'purchase_order', 0, null, null, null, null, true, '2025-01-04 09:30:00+07'),
  ('20250000-0000-0000-0019-000000000005', 'contract', 0, null, null, null, null, true, '2025-01-04 09:40:00+07'),
  ('20250000-0000-0000-0019-000000000006', 'invoice', 0, null, null, null, null, true, '2025-01-04 09:50:00+07')
ON CONFLICT (id) DO UPDATE SET
  object_type = EXCLUDED.object_type,
  min_value = EXCLUDED.min_value,
  max_value = EXCLUDED.max_value,
  is_active = EXCLUDED.is_active;

WITH matrix_steps(id, matrix_id, step_order, role_name, sla_hours) AS (
  VALUES
    ('20250000-0000-0000-0019-000000000101'::uuid, '20250000-0000-0000-0019-000000000001'::uuid, 1, 'project_manager', 24),
    ('20250000-0000-0000-0019-000000000102'::uuid, '20250000-0000-0000-0019-000000000001'::uuid, 2, 'procurement_staff', 24),
    ('20250000-0000-0000-0019-000000000103'::uuid, '20250000-0000-0000-0019-000000000002'::uuid, 1, 'project_manager', 24),
    ('20250000-0000-0000-0019-000000000104'::uuid, '20250000-0000-0000-0019-000000000002'::uuid, 2, 'finance_staff', 24),
    ('20250000-0000-0000-0019-000000000105'::uuid, '20250000-0000-0000-0019-000000000002'::uuid, 3, 'director', 48),
    ('20250000-0000-0000-0019-000000000106'::uuid, '20250000-0000-0000-0019-000000000003'::uuid, 1, 'procurement_staff', 24),
    ('20250000-0000-0000-0019-000000000107'::uuid, '20250000-0000-0000-0019-000000000003'::uuid, 2, 'director', 48),
    ('20250000-0000-0000-0019-000000000108'::uuid, '20250000-0000-0000-0019-000000000004'::uuid, 1, 'finance_staff', 24),
    ('20250000-0000-0000-0019-000000000109'::uuid, '20250000-0000-0000-0019-000000000004'::uuid, 2, 'director', 48),
    ('20250000-0000-0000-0019-000000000110'::uuid, '20250000-0000-0000-0019-000000000005'::uuid, 1, 'director', 48),
    ('20250000-0000-0000-0019-000000000111'::uuid, '20250000-0000-0000-0019-000000000006'::uuid, 1, 'finance_staff', 24)
)
INSERT INTO approval_matrix_steps (id, matrix_id, step_order, approver_role_id, sla_hours)
SELECT ms.id, ms.matrix_id, ms.step_order, r.id, ms.sla_hours
FROM matrix_steps ms
JOIN roles r ON r.name = ms.role_name
ON CONFLICT (id) DO UPDATE SET
  step_order = EXCLUDED.step_order,
  approver_role_id = EXCLUDED.approver_role_id,
  sla_hours = EXCLUDED.sla_hours;

INSERT INTO approval_requests (id, object_type, object_id, matrix_id, status, submitted_by, submitted_at, completed_at, created_at)
VALUES
  ('20250000-0000-0000-0019-000000000201', 'purchase_request', '20250000-0000-0000-0009-000000000001', '20250000-0000-0000-0019-000000000001', 'approved', '20250000-0000-0000-0001-000000000003', '2025-02-10 15:30:00+07', '2025-02-11 16:00:00+07', '2025-02-10 15:30:00+07'),
  ('20250000-0000-0000-0019-000000000202', 'purchase_request', '20250000-0000-0000-0009-000000000003', '20250000-0000-0000-0019-000000000002', 'approved', '20250000-0000-0000-0001-000000000003', '2025-07-14 15:00:00+07', '2025-07-16 17:30:00+07', '2025-07-14 15:00:00+07'),
  ('20250000-0000-0000-0019-000000000203', 'rfq_award', '20250000-0000-0000-0011-000000000003', '20250000-0000-0000-0019-000000000003', 'approved', '20250000-0000-0000-0001-000000000001', '2025-08-25 09:00:00+07', '2025-08-27 16:00:00+07', '2025-08-25 09:00:00+07'),
  ('20250000-0000-0000-0019-000000000204', 'purchase_order', '20250000-0000-0000-0020-000000000001', '20250000-0000-0000-0019-000000000004', 'approved', '20250000-0000-0000-0001-000000000001', '2025-03-03 09:00:00+07', '2025-03-04 16:00:00+07', '2025-03-03 09:00:00+07'),
  ('20250000-0000-0000-0019-000000000205', 'contract', '20250000-0000-0000-0022-000000000001', '20250000-0000-0000-0019-000000000005', 'approved', '20250000-0000-0000-0001-000000000001', '2025-09-08 09:00:00+07', '2025-09-09 16:00:00+07', '2025-09-08 09:00:00+07'),
  ('20250000-0000-0000-0019-000000000206', 'invoice', '20250000-0000-0000-0026-000000000001', '20250000-0000-0000-0019-000000000006', 'approved', '20250000-0000-0000-0001-000000000005', '2025-04-11 09:00:00+07', '2025-04-11 15:00:00+07', '2025-04-11 09:00:00+07'),
  ('20250000-0000-0000-0019-000000000207', 'purchase_request', '20250000-0000-0000-0009-000000000008', '20250000-0000-0000-0019-000000000001', 'in_review', '20250000-0000-0000-0001-000000000003', '2026-05-10 15:00:00+07', null, '2026-05-10 15:00:00+07'),
  ('20250000-0000-0000-0019-000000000208', 'purchase_request', '20250000-0000-0000-0009-000000000009', '20250000-0000-0000-0019-000000000001', 'rejected', '20250000-0000-0000-0001-000000000003', '2026-05-12 15:00:00+07', '2026-05-13 16:00:00+07', '2026-05-12 15:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  status = EXCLUDED.status,
  submitted_at = EXCLUDED.submitted_at,
  completed_at = EXCLUDED.completed_at;

WITH approval_step_seed(id, request_id, step_order, role_name, approver_id, decision, remarks, sla_deadline, decided_at, created_at) AS (
  VALUES
    ('20250000-0000-0000-0019-000000000301'::uuid, '20250000-0000-0000-0019-000000000201'::uuid, 1, 'project_manager', '20250000-0000-0000-0001-000000000003'::uuid, 'approved', 'Scope and budget line valid.', '2025-02-11 15:30:00+07'::timestamptz, '2025-02-11 09:00:00+07'::timestamptz, '2025-02-10 15:30:00+07'::timestamptz),
    ('20250000-0000-0000-0019-000000000302'::uuid, '20250000-0000-0000-0019-000000000201'::uuid, 2, 'procurement_staff', '20250000-0000-0000-0001-000000000001'::uuid, 'approved', 'Proceed RFQ competitive route.', '2025-02-12 09:00:00+07', '2025-02-11 16:00:00+07', '2025-02-11 09:00:00+07'),
    ('20250000-0000-0000-0019-000000000303'::uuid, '20250000-0000-0000-0019-000000000202'::uuid, 1, 'project_manager', '20250000-0000-0000-0001-000000000003'::uuid, 'approved', 'Critical path MEP package.', '2025-07-15 15:00:00+07', '2025-07-15 10:00:00+07', '2025-07-14 15:00:00+07'),
    ('20250000-0000-0000-0019-000000000304'::uuid, '20250000-0000-0000-0019-000000000202'::uuid, 2, 'finance_staff', '20250000-0000-0000-0001-000000000005'::uuid, 'approved', 'Budget sufficient with contingency.', '2025-07-16 10:00:00+07', '2025-07-16 09:00:00+07', '2025-07-15 10:00:00+07'),
    ('20250000-0000-0000-0019-000000000305'::uuid, '20250000-0000-0000-0019-000000000202'::uuid, 3, 'director', '20250000-0000-0000-0001-000000000007'::uuid, 'approved', 'Approved for two-envelope tender.', '2025-07-18 09:00:00+07', '2025-07-16 17:30:00+07', '2025-07-16 09:00:00+07'),
    ('20250000-0000-0000-0019-000000000306'::uuid, '20250000-0000-0000-0019-000000000203'::uuid, 1, 'procurement_staff', '20250000-0000-0000-0001-000000000001'::uuid, 'approved', 'Evaluation complete and normalized.', '2025-08-26 09:00:00+07', '2025-08-25 14:00:00+07', '2025-08-25 09:00:00+07'),
    ('20250000-0000-0000-0019-000000000307'::uuid, '20250000-0000-0000-0019-000000000203'::uuid, 2, 'director', '20250000-0000-0000-0001-000000000007'::uuid, 'approved', 'Award PT MEP Sinergi Indonesia.', '2025-08-27 14:00:00+07', '2025-08-27 16:00:00+07', '2025-08-25 14:00:00+07'),
    ('20250000-0000-0000-0019-000000000308'::uuid, '20250000-0000-0000-0019-000000000207'::uuid, 1, 'project_manager', '20250000-0000-0000-0001-000000000003'::uuid, null, null, '2026-05-11 15:00:00+07', null, '2026-05-10 15:00:00+07'),
    ('20250000-0000-0000-0019-000000000309'::uuid, '20250000-0000-0000-0019-000000000208'::uuid, 1, 'project_manager', '20250000-0000-0000-0001-000000000003'::uuid, 'rejected', 'Budget line MAT-SOLAR hanya tersisa untuk pilot awal; tambahan battery storage diminta masuk revisi budget tahun berikutnya.', '2026-05-13 15:00:00+07', '2026-05-13 16:00:00+07', '2026-05-12 15:00:00+07')
)
INSERT INTO approval_steps (id, request_id, step_order, approver_role_id, approver_id, decision, remarks, sla_deadline, decided_at, created_at)
SELECT s.id, s.request_id, s.step_order, r.id, s.approver_id, s.decision, s.remarks, s.sla_deadline, s.decided_at, s.created_at
FROM approval_step_seed s
JOIN roles r ON r.name = s.role_name
ON CONFLICT (id) DO UPDATE SET
  approver_role_id = EXCLUDED.approver_role_id,
  approver_id = EXCLUDED.approver_id,
  decision = EXCLUDED.decision,
  remarks = EXCLUDED.remarks,
  sla_deadline = EXCLUDED.sla_deadline,
  decided_at = EXCLUDED.decided_at;

INSERT INTO purchase_orders (
  id, po_number, project_id, vendor_id, rfq_id, award_reference, total_value, tax_amount,
  payment_terms, warranty_months, retention_percentage, status, issued_at, acknowledged_at,
  budget_line_id, created_by, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0020-000000000001', 'PO-2025-0001', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0002-000000000001', '20250000-0000-0000-0011-000000000001', 'AWD-RFQ-2025-0001', 2226000000, 244860000, 'Net 30 setelah GRN dan invoice lengkap', 3, 0, 'closed', '2025-03-04 16:30:00+07', '2025-03-05 09:00:00+07', '20250000-0000-0000-0006-000000000001', '20250000-0000-0000-0001-000000000001', '2025-03-03 09:00:00+07', '2025-05-10 09:00:00+07'),
  ('20250000-0000-0000-0020-000000000002', 'PO-2025-0002', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0002-000000000002', '20250000-0000-0000-0011-000000000002', 'AWD-RFQ-2025-0002', 3055600000, 336116000, 'Net 30 setelah GRN dan invoice lengkap', 6, 0, 'closed', '2025-04-02 16:30:00+07', '2025-04-03 09:00:00+07', '20250000-0000-0000-0006-000000000002', '20250000-0000-0000-0001-000000000001', '2025-04-01 09:00:00+07', '2025-08-15 09:00:00+07'),
  ('20250000-0000-0000-0020-000000000003', 'PO-2025-0003', '20250000-0000-0000-0003-000000000002', '20250000-0000-0000-0002-000000000005', '20250000-0000-0000-0011-000000000004', 'AWD-RFQ-2025-0004', 2208000000, 242880000, 'Net 30 setelah GRN dan invoice lengkap', 3, 0, 'closed', '2025-10-10 16:30:00+07', '2025-10-11 09:00:00+07', '20250000-0000-0000-0006-000000000005', '20250000-0000-0000-0001-000000000001', '2025-10-08 09:00:00+07', '2026-01-15 09:00:00+07'),
  ('20250000-0000-0000-0020-000000000004', 'PO-2026-0001', '20250000-0000-0000-0003-000000000001', '20250000-0000-0000-0002-000000000004', '20250000-0000-0000-0011-000000000005', 'AWD-RFQ-2026-0001', 5250000000, 577500000, 'Milestone payment, retention 5%', 12, 5, 'acknowledged', '2026-03-08 16:30:00+07', '2026-03-09 09:00:00+07', '20250000-0000-0000-0006-000000000004', '20250000-0000-0000-0001-000000000001', '2026-03-05 09:00:00+07', '2026-05-10 09:00:00+07'),
  ('20250000-0000-0000-0020-000000000005', 'PO-2026-0002', '20250000-0000-0000-0003-000000000002', '20250000-0000-0000-0002-000000000006', '20250000-0000-0000-0011-000000000006', 'AWD-RFQ-2026-0002', 1150000000, 126500000, 'Net 30 after monthly progress', 3, 0, 'closed', '2026-03-10 16:30:00+07', '2026-03-11 09:00:00+07', '20250000-0000-0000-0006-000000000006', '20250000-0000-0000-0001-000000000001', '2026-03-08 09:00:00+07', '2026-04-25 09:00:00+07')
ON CONFLICT (po_number) DO UPDATE SET
  vendor_id = EXCLUDED.vendor_id,
  rfq_id = EXCLUDED.rfq_id,
  award_reference = EXCLUDED.award_reference,
  total_value = EXCLUDED.total_value,
  tax_amount = EXCLUDED.tax_amount,
  payment_terms = EXCLUDED.payment_terms,
  warranty_months = EXCLUDED.warranty_months,
  retention_percentage = EXCLUDED.retention_percentage,
  status = EXCLUDED.status,
  issued_at = EXCLUDED.issued_at,
  acknowledged_at = EXCLUDED.acknowledged_at,
  budget_line_id = EXCLUDED.budget_line_id,
  updated_at = EXCLUDED.updated_at;

INSERT INTO po_line_items (id, po_id, description, quantity, unit, unit_price, tax_rate, total_price, delivery_date, delivery_location, sort_order, created_at)
VALUES
  ('20250000-0000-0000-0021-000000000001', '20250000-0000-0000-0020-000000000001', 'Ready Mix Concrete K-300', 1800, 'm3', 910000, 11, 1638000000, '2025-03-20', 'Emerald Residence Tower A', 1, '2025-03-03 09:10:00+07'),
  ('20250000-0000-0000-0021-000000000002', '20250000-0000-0000-0020-000000000001', 'Ready Mix Concrete K-350', 600, 'm3', 980000, 11, 588000000, '2025-03-25', 'Emerald Residence Tower A', 2, '2025-03-03 09:11:00+07'),
  ('20250000-0000-0000-0021-000000000003', '20250000-0000-0000-0020-000000000002', 'Besi Beton Ulir D16', 9500, 'batang', 128000, 11, 1216000000, '2025-04-20', 'Emerald Residence Tower A', 1, '2025-04-01 09:10:00+07'),
  ('20250000-0000-0000-0021-000000000004', '20250000-0000-0000-0020-000000000002', 'Besi Beton Ulir D19', 6800, 'batang', 177000, 11, 1203600000, '2025-04-20', 'Emerald Residence Tower A', 2, '2025-04-01 09:11:00+07'),
  ('20250000-0000-0000-0021-000000000005', '20250000-0000-0000-0020-000000000002', 'Wiremesh M8', 1200, 'lembar', 530000, 11, 636000000, '2025-04-25', 'Emerald Residence Tower A', 3, '2025-04-01 09:12:00+07'),
  ('20250000-0000-0000-0021-000000000006', '20250000-0000-0000-0020-000000000003', 'Homogeneous Tile 60x60', 12000, 'm2', 145000, 11, 1740000000, '2025-11-20', 'Sentra Niaga Bekasi', 1, '2025-10-08 09:10:00+07'),
  ('20250000-0000-0000-0021-000000000007', '20250000-0000-0000-0020-000000000003', 'Tile Adhesive', 6000, 'sak', 78000, 11, 468000000, '2025-11-20', 'Sentra Niaga Bekasi', 2, '2025-10-08 09:11:00+07'),
  ('20250000-0000-0000-0021-000000000008', '20250000-0000-0000-0020-000000000004', 'Passenger Lift 1000kg', 4, 'unit', 1312500000, 11, 5250000000, '2026-10-10', 'Emerald Residence Tower A', 1, '2026-03-05 09:10:00+07'),
  ('20250000-0000-0000-0021-000000000009', '20250000-0000-0000-0020-000000000005', 'Landscape Works Lump Sum', 1, 'lot', 1150000000, 11, 1150000000, '2026-04-20', 'Sentra Niaga Bekasi', 1, '2026-03-08 09:10:00+07')
ON CONFLICT (id) DO UPDATE SET
  description = EXCLUDED.description,
  quantity = EXCLUDED.quantity,
  unit = EXCLUDED.unit,
  unit_price = EXCLUDED.unit_price,
  tax_rate = EXCLUDED.tax_rate,
  total_price = EXCLUDED.total_price,
  delivery_date = EXCLUDED.delivery_date,
  delivery_location = EXCLUDED.delivery_location,
  sort_order = EXCLUDED.sort_order;

INSERT INTO contracts (
  id, contract_number, title, vendor_id, project_id, scope, original_value,
  current_value, contract_type, start_date, end_date, revised_end_date,
  payment_terms, retention_percentage, liquidated_damages_rate,
  defect_liability_days, insurance_requirements, performance_bond_percentage,
  advance_payment_bond_percentage, change_order_rules, termination_clause,
  status, legal_reviewer_id, created_by, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0022-000000000001', 'CTR-2025-0001', 'Main MEP Works Emerald Residence Tower A', '20250000-0000-0000-0002-000000000003', '20250000-0000-0000-0003-000000000001', 'Design, supply, install, testing commissioning, and as-built documentation for main MEP system.', 12150000000, 12450000000, 'design_build', '2025-09-15', '2026-07-15', null, 'Monthly progress payment after QS verification; retention 5%', 5, 0.10, 365, 'CAR insurance and worker accident coverage required.', 5, 0, 'VO requires PM, QS, finance, and director approval before work execution.', 'Termination allowed for material breach after 14-day cure notice.', 'active', '20250000-0000-0000-0001-000000000007', '20250000-0000-0000-0001-000000000001', '2025-09-08 09:00:00+07', '2026-05-10 09:00:00+07'),
  ('20250000-0000-0000-0022-000000000002', 'CTR-2026-0001', 'Infrastructure Works Serpong Garden Townhouse', '20250000-0000-0000-0002-000000000003', '20250000-0000-0000-0003-000000000003', 'Estate road, drainage, utility corridor, testing, and as-built drawing.', 8700000000, 8700000000, 'lumpsum', '2026-04-15', '2026-11-30', null, 'Monthly progress payment after QS verification; retention 5%', 5, 0.10, 180, 'CAR insurance and public liability insurance required.', 5, 0, 'VO requires written instruction and approved rate analysis.', 'Termination allowed for persistent delay beyond 21 days.', 'active', '20250000-0000-0000-0001-000000000007', '20250000-0000-0000-0001-000000000001', '2026-04-10 09:00:00+07', '2026-05-20 09:00:00+07'),
  ('20250000-0000-0000-0022-000000000003', 'CTR-2026-0002', 'Landscape Final Works Sentra Niaga Bekasi', '20250000-0000-0000-0002-000000000006', '20250000-0000-0000-0003-000000000002', 'Softscape, hardscape, irrigation, and maintenance period for commercial plaza handover.', 1150000000, 1150000000, 'lumpsum', '2026-03-12', '2026-04-20', null, 'Monthly progress payment after QS verification', 0, 0.05, 90, 'Public liability insurance required.', 0, 0, 'Minor variation capped at 5% with PM approval.', 'Termination allowed if vendor fails handover date.', 'completed', '20250000-0000-0000-0001-000000000007', '20250000-0000-0000-0001-000000000001', '2026-03-10 09:00:00+07', '2026-04-25 09:00:00+07')
ON CONFLICT (contract_number) DO UPDATE SET
  title = EXCLUDED.title,
  vendor_id = EXCLUDED.vendor_id,
  project_id = EXCLUDED.project_id,
  scope = EXCLUDED.scope,
  original_value = EXCLUDED.original_value,
  current_value = EXCLUDED.current_value,
  contract_type = EXCLUDED.contract_type,
  start_date = EXCLUDED.start_date,
  end_date = EXCLUDED.end_date,
  revised_end_date = EXCLUDED.revised_end_date,
  payment_terms = EXCLUDED.payment_terms,
  retention_percentage = EXCLUDED.retention_percentage,
  status = EXCLUDED.status,
  updated_at = EXCLUDED.updated_at;

INSERT INTO contract_milestones (id, contract_id, description, due_date, deliverable, status, completed_at, created_at)
VALUES
  ('20250000-0000-0000-0023-000000000001', '20250000-0000-0000-0022-000000000001', 'MEP Shop Drawing Approved', '2025-10-30', 'Approved shop drawing and material approval', 'completed', '2025-10-28 16:00:00+07', '2025-09-15 09:00:00+07'),
  ('20250000-0000-0000-0023-000000000002', '20250000-0000-0000-0022-000000000001', 'MEP Rough-In Level 1-10', '2026-03-30', 'Inspection record and progress report', 'completed', '2026-03-28 16:00:00+07', '2025-09-15 09:10:00+07'),
  ('20250000-0000-0000-0023-000000000003', '20250000-0000-0000-0022-000000000001', 'Testing and Commissioning', '2026-07-15', 'Commissioning report and as-built drawing', 'in_progress', null, '2025-09-15 09:20:00+07'),
  ('20250000-0000-0000-0023-000000000004', '20250000-0000-0000-0022-000000000002', 'Main Drainage Completion', '2026-07-30', 'Flow test and as-built survey', 'in_progress', null, '2026-04-15 09:00:00+07'),
  ('20250000-0000-0000-0023-000000000005', '20250000-0000-0000-0022-000000000003', 'Landscape Handover', '2026-04-20', 'Handover checklist and maintenance manual', 'completed', '2026-04-20 15:30:00+07', '2026-03-12 09:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  description = EXCLUDED.description,
  due_date = EXCLUDED.due_date,
  deliverable = EXCLUDED.deliverable,
  status = EXCLUDED.status,
  completed_at = EXCLUDED.completed_at;

INSERT INTO variation_orders (id, vo_number, contract_id, reason, scope_change, quantity_change, price_change, schedule_impact_days, status, created_by, created_at, updated_at)
VALUES
  ('20250000-0000-0000-0024-000000000001', 'VO-CTR-2025-0001-001', '20250000-0000-0000-0022-000000000001', 'Design revision after tenant retail power requirement changed.', 'Additional feeder panel, cable tray modification, and extra testing point.', 1, 300000000, 0, 'approved', '20250000-0000-0000-0001-000000000003', '2026-02-10 09:00:00+07', '2026-02-15 16:00:00+07')
ON CONFLICT (vo_number) DO UPDATE SET
  reason = EXCLUDED.reason,
  scope_change = EXCLUDED.scope_change,
  quantity_change = EXCLUDED.quantity_change,
  price_change = EXCLUDED.price_change,
  schedule_impact_days = EXCLUDED.schedule_impact_days,
  status = EXCLUDED.status,
  updated_at = EXCLUDED.updated_at;

INSERT INTO grns (id, grn_number, po_id, vendor_id, project_id, received_date, receiver_id, notes, created_at)
VALUES
  ('20250000-0000-0000-0025-000000000001', 'GRN-PRJ2025001-0001', '20250000-0000-0000-0020-000000000001', '20250000-0000-0000-0002-000000000001', '20250000-0000-0000-0003-000000000001', '2025-03-28', '20250000-0000-0000-0001-000000000008', 'Concrete delivery batch 1 accepted after slump and cylinder sampling.', '2025-03-28 16:00:00+07'),
  ('20250000-0000-0000-0025-000000000002', 'GRN-PRJ2025001-0002', '20250000-0000-0000-0020-000000000002', '20250000-0000-0000-0002-000000000002', '20250000-0000-0000-0003-000000000001', '2025-05-05', '20250000-0000-0000-0001-000000000008', 'Rebar delivery accepted with mill certificate.', '2025-05-05 16:00:00+07'),
  ('20250000-0000-0000-0025-000000000003', 'GRN-PRJ2025002-0001', '20250000-0000-0000-0020-000000000003', '20250000-0000-0000-0002-000000000005', '20250000-0000-0000-0003-000000000002', '2025-11-25', '20250000-0000-0000-0001-000000000008', 'Tile delivery accepted; 30 boxes chipped and replaced by vendor.', '2025-11-25 16:00:00+07')
ON CONFLICT (project_id, grn_number) DO UPDATE SET
  po_id = EXCLUDED.po_id,
  vendor_id = EXCLUDED.vendor_id,
  received_date = EXCLUDED.received_date,
  receiver_id = EXCLUDED.receiver_id,
  notes = EXCLUDED.notes;

INSERT INTO grn_line_items (id, grn_id, po_line_item_id, ordered_quantity, received_quantity, accepted_quantity, rejected_quantity, quality_status, rejection_note, created_at)
VALUES
  ('20250000-0000-0000-0025-000000000101', '20250000-0000-0000-0025-000000000001', '20250000-0000-0000-0021-000000000001', 1800, 1800, 1800, 0, 'accepted', null, '2025-03-28 16:10:00+07'),
  ('20250000-0000-0000-0025-000000000102', '20250000-0000-0000-0025-000000000001', '20250000-0000-0000-0021-000000000002', 600, 600, 600, 0, 'accepted', null, '2025-03-28 16:11:00+07'),
  ('20250000-0000-0000-0025-000000000103', '20250000-0000-0000-0025-000000000002', '20250000-0000-0000-0021-000000000003', 9500, 9500, 9500, 0, 'accepted', null, '2025-05-05 16:10:00+07'),
  ('20250000-0000-0000-0025-000000000104', '20250000-0000-0000-0025-000000000002', '20250000-0000-0000-0021-000000000004', 6800, 6800, 6800, 0, 'accepted', null, '2025-05-05 16:11:00+07'),
  ('20250000-0000-0000-0025-000000000105', '20250000-0000-0000-0025-000000000002', '20250000-0000-0000-0021-000000000005', 1200, 1200, 1200, 0, 'accepted', null, '2025-05-05 16:12:00+07'),
  ('20250000-0000-0000-0025-000000000106', '20250000-0000-0000-0025-000000000003', '20250000-0000-0000-0021-000000000006', 12000, 12000, 11970, 30, 'accepted_with_deviation', '30 boxes chipped; replacement accepted through vendor credit note.', '2025-11-25 16:10:00+07'),
  ('20250000-0000-0000-0025-000000000107', '20250000-0000-0000-0025-000000000003', '20250000-0000-0000-0021-000000000007', 6000, 6000, 6000, 0, 'accepted', null, '2025-11-25 16:11:00+07')
ON CONFLICT (id) DO UPDATE SET
  ordered_quantity = EXCLUDED.ordered_quantity,
  received_quantity = EXCLUDED.received_quantity,
  accepted_quantity = EXCLUDED.accepted_quantity,
  rejected_quantity = EXCLUDED.rejected_quantity,
  quality_status = EXCLUDED.quality_status,
  rejection_note = EXCLUDED.rejection_note;

INSERT INTO progress_claims (
  id, claim_number, contract_id, period_start, period_end, claimed_progress,
  previous_cumulative, current_progress, cumulative_progress, retention_percentage,
  deductions, status, qs_verified_by, approved_by, created_at
)
VALUES
  ('20250000-0000-0000-0024-000000000101', 'CLM-2025-0001', '20250000-0000-0000-0022-000000000001', '2025-09-15', '2025-10-31', 15, 0, 15, 15, 5, '[]'::jsonb, 'approved', '20250000-0000-0000-0001-000000000004', '20250000-0000-0000-0001-000000000003', '2025-11-02 09:00:00+07'),
  ('20250000-0000-0000-0024-000000000102', 'CLM-2026-0001', '20250000-0000-0000-0022-000000000001', '2026-01-01', '2026-03-31', 45, 15, 30, 45, 5, '[{"type":"site_cleaning","amount":25000000}]'::jsonb, 'approved', '20250000-0000-0000-0001-000000000004', '20250000-0000-0000-0001-000000000003', '2026-04-02 09:00:00+07'),
  ('20250000-0000-0000-0024-000000000103', 'CLM-2026-0002', '20250000-0000-0000-0022-000000000002', '2026-04-15', '2026-05-15', 22, 0, 22, 22, 5, '[]'::jsonb, 'qs_verified', '20250000-0000-0000-0001-000000000004', null, '2026-05-17 09:00:00+07'),
  ('20250000-0000-0000-0024-000000000104', 'CLM-2026-0003', '20250000-0000-0000-0022-000000000003', '2026-03-12', '2026-04-20', 100, 0, 100, 100, 0, '[]'::jsonb, 'approved', '20250000-0000-0000-0001-000000000004', '20250000-0000-0000-0001-000000000003', '2026-04-22 09:00:00+07')
ON CONFLICT (contract_id, claim_number) DO UPDATE SET
  period_start = EXCLUDED.period_start,
  period_end = EXCLUDED.period_end,
  claimed_progress = EXCLUDED.claimed_progress,
  previous_cumulative = EXCLUDED.previous_cumulative,
  current_progress = EXCLUDED.current_progress,
  cumulative_progress = EXCLUDED.cumulative_progress,
  retention_percentage = EXCLUDED.retention_percentage,
  deductions = EXCLUDED.deductions,
  status = EXCLUDED.status,
  qs_verified_by = EXCLUDED.qs_verified_by,
  approved_by = EXCLUDED.approved_by;

INSERT INTO invoices (
  id, invoice_number, vendor_id, po_id, contract_id, invoice_date, value,
  tax_invoice_number, status, match_status, discrepancy_details, verified_by,
  verified_at, paid_at, created_at, updated_at
)
VALUES
  ('20250000-0000-0000-0026-000000000001', 'INV-BPR-2025-031', '20250000-0000-0000-0002-000000000001', '20250000-0000-0000-0020-000000000001', null, '2025-04-05', 2470860000, '010.009-25.00000031', 'paid', 'matched', null, '20250000-0000-0000-0001-000000000005', '2025-04-10 15:00:00+07', '2025-04-25 10:00:00+07', '2025-04-05 09:00:00+07', '2025-04-25 10:00:00+07'),
  ('20250000-0000-0000-0026-000000000002', 'INV-BNF-2025-044', '20250000-0000-0000-0002-000000000002', '20250000-0000-0000-0020-000000000002', null, '2025-05-12', 3391716000, '010.009-25.00000044', 'paid', 'matched', null, '20250000-0000-0000-0001-000000000005', '2025-05-16 15:00:00+07', '2025-06-05 10:00:00+07', '2025-05-12 09:00:00+07', '2025-06-05 10:00:00+07'),
  ('20250000-0000-0000-0026-000000000003', 'INV-MEP-2025-101', '20250000-0000-0000-0002-000000000003', null, '20250000-0000-0000-0022-000000000001', '2025-11-05', 1913625000, '010.009-25.00000101', 'paid', 'matched', null, '20250000-0000-0000-0001-000000000005', '2025-11-10 15:00:00+07', '2025-11-28 10:00:00+07', '2025-11-05 09:00:00+07', '2025-11-28 10:00:00+07'),
  ('20250000-0000-0000-0026-000000000004', 'INV-SKA-2025-080', '20250000-0000-0000-0002-000000000005', '20250000-0000-0000-0020-000000000003', null, '2025-12-01', 2450880000, '010.009-25.00000080', 'paid', 'discrepancy', '{"issue":"30 boxes chipped; vendor issued replacement/credit note before payment","credit_note":"CN-SKA-2025-014"}'::jsonb, '20250000-0000-0000-0001-000000000005', '2025-12-08 15:00:00+07', '2025-12-28 10:00:00+07', '2025-12-01 09:00:00+07', '2025-12-28 10:00:00+07'),
  ('20250000-0000-0000-0026-000000000005', 'INV-MEP-2026-017', '20250000-0000-0000-0002-000000000003', null, '20250000-0000-0000-0022-000000000001', '2026-04-05', 3703500000, '010.009-26.00000017', 'approved_for_payment', 'matched', null, '20250000-0000-0000-0001-000000000005', '2026-04-12 15:00:00+07', null, '2026-04-05 09:00:00+07', '2026-04-12 15:00:00+07'),
  ('20250000-0000-0000-0026-000000000006', 'INV-LHL-2026-009', '20250000-0000-0000-0002-000000000006', '20250000-0000-0000-0020-000000000005', '20250000-0000-0000-0022-000000000003', '2026-04-25', 1276500000, '010.009-26.00000009', 'paid', 'matched', null, '20250000-0000-0000-0001-000000000005', '2026-04-27 15:00:00+07', '2026-05-12 10:00:00+07', '2026-04-25 09:00:00+07', '2026-05-12 10:00:00+07'),
  ('20250000-0000-0000-0026-000000000007', 'INV-LTM-2026-006', '20250000-0000-0000-0002-000000000004', '20250000-0000-0000-0020-000000000004', null, '2026-05-15', 577500000, '010.009-26.00000006', 'pending_verification', 'pending', null, null, null, null, '2026-05-15 09:00:00+07', '2026-05-15 09:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  invoice_number = EXCLUDED.invoice_number,
  vendor_id = EXCLUDED.vendor_id,
  po_id = EXCLUDED.po_id,
  contract_id = EXCLUDED.contract_id,
  invoice_date = EXCLUDED.invoice_date,
  value = EXCLUDED.value,
  tax_invoice_number = EXCLUDED.tax_invoice_number,
  status = EXCLUDED.status,
  match_status = EXCLUDED.match_status,
  discrepancy_details = EXCLUDED.discrepancy_details,
  verified_by = EXCLUDED.verified_by,
  verified_at = EXCLUDED.verified_at,
  paid_at = EXCLUDED.paid_at,
  updated_at = EXCLUDED.updated_at;

INSERT INTO performance_reviews (
  id, vendor_id, po_id, contract_id, reviewer_id, delivery_timeliness,
  quality_compliance, document_completeness, communication, hse_compliance,
  claim_dispute_history, overall_score, remarks, status, triggered_at,
  submitted_at, created_at
)
VALUES
  ('20250000-0000-0000-0027-000000000001', '20250000-0000-0000-0002-000000000001', '20250000-0000-0000-0020-000000000001', null, '20250000-0000-0000-0001-000000000004', 5, 5, 4, 5, 4, 5, 4.67, 'Delivery reliable and concrete quality test results accepted.', 'submitted', '2025-04-01 09:00:00+07', '2025-04-03 15:00:00+07', '2025-04-01 09:00:00+07'),
  ('20250000-0000-0000-0027-000000000002', '20250000-0000-0000-0002-000000000002', '20250000-0000-0000-0020-000000000002', null, '20250000-0000-0000-0001-000000000004', 4, 5, 5, 4, 4, 5, 4.50, 'Good document traceability and acceptable delivery staging.', 'submitted', '2025-05-10 09:00:00+07', '2025-05-12 15:00:00+07', '2025-05-10 09:00:00+07'),
  ('20250000-0000-0000-0027-000000000003', '20250000-0000-0000-0002-000000000003', null, '20250000-0000-0000-0022-000000000001', '20250000-0000-0000-0001-000000000004', 4, 4, 4, 4, 4, 4, 4.00, 'MEP progress acceptable, additional follow-up needed on commissioning documentation.', 'submitted', '2026-04-05 09:00:00+07', '2026-04-08 15:00:00+07', '2026-04-05 09:00:00+07'),
  ('20250000-0000-0000-0027-000000000004', '20250000-0000-0000-0002-000000000005', '20250000-0000-0000-0020-000000000003', null, '20250000-0000-0000-0001-000000000004', 4, 3, 4, 4, 4, 3, 3.67, 'Minor quality issue resolved with replacement and credit note.', 'submitted', '2025-12-10 09:00:00+07', '2025-12-12 15:00:00+07', '2025-12-10 09:00:00+07'),
  ('20250000-0000-0000-0027-000000000005', '20250000-0000-0000-0002-000000000006', '20250000-0000-0000-0020-000000000005', '20250000-0000-0000-0022-000000000003', '20250000-0000-0000-0001-000000000004', 5, 4, 4, 5, 4, 5, 4.50, 'Landscape handover achieved before plaza opening date.', 'submitted', '2026-04-25 09:00:00+07', '2026-04-27 15:00:00+07', '2026-04-25 09:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  delivery_timeliness = EXCLUDED.delivery_timeliness,
  quality_compliance = EXCLUDED.quality_compliance,
  document_completeness = EXCLUDED.document_completeness,
  communication = EXCLUDED.communication,
  hse_compliance = EXCLUDED.hse_compliance,
  claim_dispute_history = EXCLUDED.claim_dispute_history,
  overall_score = EXCLUDED.overall_score,
  remarks = EXCLUDED.remarks,
  status = EXCLUDED.status,
  submitted_at = EXCLUDED.submitted_at;

INSERT INTO fraud_flags (
  id, flag_type, severity, object_type, object_id, vendor_id, description,
  evidence, status, detected_at, resolved_at, resolved_by
)
VALUES
  ('20250000-0000-0000-0027-000000000101', 'single_vendor_direct_appointment', 'medium', 'rfq', '20250000-0000-0000-0011-000000000006', '20250000-0000-0000-0002-000000000006', 'Direct appointment landscape package used one vendor; approved override exists and handover timeline justification documented.', '{"rfq_number":"RFQ-2026-0002","override":"approved","reason":"handover continuity"}'::jsonb, 'resolved', '2026-02-22 09:00:00+07', '2026-02-23 16:00:00+07', '20250000-0000-0000-0001-000000000009'),
  ('20250000-0000-0000-0027-000000000102', 'vendor_quality_discrepancy', 'low', 'invoice', '20250000-0000-0000-0026-000000000004', '20250000-0000-0000-0002-000000000005', 'Tile delivery had damaged boxes; discrepancy resolved with credit note before payment.', '{"invoice":"INV-SKA-2025-080","credit_note":"CN-SKA-2025-014","rejected_boxes":30}'::jsonb, 'resolved', '2025-12-02 09:00:00+07', '2025-12-08 15:00:00+07', '20250000-0000-0000-0001-000000000009'),
  ('20250000-0000-0000-0027-000000000103', 'restricted_vendor_catalog', 'high', 'vendor', '20250000-0000-0000-0002-000000000008', '20250000-0000-0000-0002-000000000008', 'Interior vendor remains restricted due incomplete capacity documentation and prior late delivery history.', '{"vendor_status":"restricted","pending_document":"portfolio verification"}'::jsonb, 'investigating', '2026-04-11 09:00:00+07', null, null)
ON CONFLICT (id) DO UPDATE SET
  severity = EXCLUDED.severity,
  description = EXCLUDED.description,
  evidence = EXCLUDED.evidence,
  status = EXCLUDED.status,
  resolved_at = EXCLUDED.resolved_at,
  resolved_by = EXCLUDED.resolved_by;

INSERT INTO sod_actions (id, user_id, action_type, object_type, object_id, created_at)
VALUES
  ('20250000-0000-0000-0027-000000000201', '20250000-0000-0000-0001-000000000003', 'created_pr', 'purchase_request', '20250000-0000-0000-0009-000000000001', '2025-02-10 09:00:00+07'),
  ('20250000-0000-0000-0027-000000000202', '20250000-0000-0000-0001-000000000001', 'created_rfq', 'rfq', '20250000-0000-0000-0011-000000000001', '2025-02-12 09:00:00+07'),
  ('20250000-0000-0000-0027-000000000203', '20250000-0000-0000-0001-000000000005', 'verified_invoice', 'invoice', '20250000-0000-0000-0026-000000000001', '2025-04-10 15:00:00+07'),
  ('20250000-0000-0000-0027-000000000204', '20250000-0000-0000-0001-000000000007', 'approved_award', 'rfq', '20250000-0000-0000-0011-000000000003', '2025-08-27 16:00:00+07'),
  ('20250000-0000-0000-0027-000000000205', '20250000-0000-0000-0001-000000000009', 'reviewed_fraud_flag', 'fraud_flag', '20250000-0000-0000-0027-000000000101', '2026-02-23 16:00:00+07')
ON CONFLICT (user_id, action_type, object_type, object_id) DO NOTHING;

INSERT INTO notification_preferences (id, user_id, event_type, in_app_enabled, email_enabled)
SELECT
  ('20250000-0000-0000-0029-' || lpad(row_number() OVER (ORDER BY u.email, e.event_type)::text, 12, '0'))::uuid,
  u.id,
  e.event_type,
  true,
  CASE WHEN e.event_type = 'daily_digest' THEN false ELSE true END
FROM users u
CROSS JOIN (VALUES
  ('approval_assigned'),
  ('rfq_published'),
  ('bid_submitted'),
  ('invoice_pending_verification'),
  ('daily_digest')
) e(event_type)
WHERE u.email LIKE '%@nusaproperti.co.id'
ON CONFLICT (user_id, event_type) DO UPDATE SET
  in_app_enabled = EXCLUDED.in_app_enabled,
  email_enabled = EXCLUDED.email_enabled;

INSERT INTO notifications (id, user_id, event_type, title, body, payload, is_read, read_at, email_sent, created_at)
VALUES
  ('20250000-0000-0000-0029-000000000101', '20250000-0000-0000-0001-000000000001', 'rfq_published', 'RFQ Ready Mix Concrete published', 'RFQ-2025-0001 has been published to invited vendors.', '{"rfq_number":"RFQ-2025-0001"}'::jsonb, true, '2025-02-12 11:00:00+07', true, '2025-02-12 10:00:00+07'),
  ('20250000-0000-0000-0029-000000000102', '20250000-0000-0000-0001-000000000005', 'invoice_pending_verification', 'Invoice requires verification', 'INV-LTM-2026-006 is pending verification.', '{"invoice_number":"INV-LTM-2026-006"}'::jsonb, false, null, true, '2026-05-15 09:10:00+07'),
  ('20250000-0000-0000-0029-000000000103', '20250000-0000-0000-0001-000000000003', 'approval_assigned', 'Solar panel PR approval pending', 'PR-2026-0004 is waiting for project manager review.', '{"pr_number":"PR-2026-0004"}'::jsonb, false, null, true, '2026-05-10 15:05:00+07'),
  ('20250000-0000-0000-0029-000000000104', '20250000-0000-0000-0001-000000000006', 'evaluation_assigned', 'Infrastructure bid evaluation in progress', 'RFQ-2026-0003 requires technical scoring completion.', '{"rfq_number":"RFQ-2026-0003"}'::jsonb, false, null, true, '2026-03-30 11:05:00+07'),
  ('20250000-0000-0000-0029-000000000105', '20250000-0000-0000-0001-000000000009', 'fraud_flag_created', 'Restricted vendor flag created', 'CV Karya Mandiri Interior has an open restricted vendor flag.', '{"vendor":"CV Karya Mandiri Interior"}'::jsonb, false, null, true, '2026-04-11 09:05:00+07')
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title,
  body = EXCLUDED.body,
  payload = EXCLUDED.payload,
  is_read = EXCLUDED.is_read,
  read_at = EXCLUDED.read_at,
  email_sent = EXCLUDED.email_sent;

INSERT INTO login_history (id, user_id, ip_address, user_agent, outcome, created_at)
VALUES
  ('20250000-0000-0000-0029-000000000201', '20250000-0000-0000-0001-000000000001', '10.10.1.21', 'Mozilla/5.0 Procurement Workstation', 'success', '2025-01-05 08:15:00+07'),
  ('20250000-0000-0000-0029-000000000202', '20250000-0000-0000-0001-000000000003', '10.10.2.14', 'Mozilla/5.0 Project Office', 'success', '2025-02-10 08:50:00+07'),
  ('20250000-0000-0000-0029-000000000203', '20250000-0000-0000-0001-000000000005', '10.10.3.11', 'Mozilla/5.0 Finance Office', 'success', '2025-04-10 08:55:00+07'),
  ('20250000-0000-0000-0029-000000000204', '20250000-0000-0000-0001-000000000021', '103.85.12.10', 'Mozilla/5.0 Vendor Portal', 'success', '2025-02-23 14:45:00+07'),
  ('20250000-0000-0000-0029-000000000205', '20250000-0000-0000-0001-000000000027', '114.125.44.72', 'Mozilla/5.0 Vendor Portal', 'success', '2026-05-21 08:50:00+07')
ON CONFLICT (id) DO UPDATE SET
  user_id = EXCLUDED.user_id,
  ip_address = EXCLUDED.ip_address,
  user_agent = EXCLUDED.user_agent,
  outcome = EXCLUDED.outcome,
  created_at = EXCLUDED.created_at;

INSERT INTO api_keys (id, user_id, key_hash, key_prefix, name, status, last_used_at, expires_at, created_at)
VALUES
  ('20250000-0000-0000-0029-000000000301', '20250000-0000-0000-0001-000000000005', encode(digest('finance-integration-2025', 'sha256'), 'hex'), 'fin2025a', 'Finance ERP Integration', 'active', '2026-05-20 06:00:00+07', '2026-12-31 23:59:59+07', '2025-01-15 09:00:00+07')
ON CONFLICT (id) DO UPDATE SET
  key_hash = EXCLUDED.key_hash,
  key_prefix = EXCLUDED.key_prefix,
  name = EXCLUDED.name,
  status = EXCLUDED.status,
  last_used_at = EXCLUDED.last_used_at,
  expires_at = EXCLUDED.expires_at;

WITH audit_seed(n, actor_id, actor_type, action, object_type, object_id, before_state, after_state, ip_address, user_agent, created_at) AS (
  VALUES
    (1, '20250000-0000-0000-0001-000000000001'::uuid, 'internal', 'create', 'procurement_plan', '20250000-0000-0000-0007-000000000001'::uuid, null::jsonb, '{"status":"locked"}'::jsonb, '10.10.1.21'::inet, 'Mozilla/5.0 Procurement Workstation', '2025-01-23 09:00:00+07'::timestamptz),
    (2, '20250000-0000-0000-0001-000000000003', 'internal', 'submit', 'purchase_request', '20250000-0000-0000-0009-000000000001', '{"status":"draft"}', '{"status":"submitted"}', '10.10.2.14', 'Mozilla/5.0 Project Office', '2025-02-10 15:30:00+07'),
    (3, '20250000-0000-0000-0001-000000000002', 'internal', 'publish', 'rfq', '20250000-0000-0000-0011-000000000001', '{"status":"draft"}', '{"status":"published"}', '10.10.1.22', 'Mozilla/5.0 Procurement Workstation', '2025-02-12 10:00:00+07'),
    (4, '20250000-0000-0000-0001-000000000021', 'vendor', 'submit', 'bid', '20250000-0000-0000-0014-000000000001', '{"status":"draft"}', '{"status":"submitted","total_price":2226000000}', '103.85.12.10', 'Mozilla/5.0 Vendor Portal', '2025-02-23 15:10:00+07'),
    (5, '20250000-0000-0000-0001-000000000005', 'internal', 'verify', 'invoice', '20250000-0000-0000-0026-000000000001', '{"status":"pending_verification"}', '{"status":"verified","match_status":"matched"}', '10.10.3.11', 'Mozilla/5.0 Finance Office', '2025-04-10 15:00:00+07'),
    (6, '20250000-0000-0000-0001-000000000008', 'internal', 'receive', 'grn', '20250000-0000-0000-0025-000000000002', null, '{"grn_number":"GRN-PRJ2025001-0002"}', '10.10.2.41', 'Mozilla/5.0 Site Tablet', '2025-05-05 16:00:00+07'),
    (7, '20250000-0000-0000-0001-000000000001', 'internal', 'issue', 'addendum', '20250000-0000-0000-0013-000000000201', null, '{"title":"Addendum 01 - Updated MEP Single Line Diagram"}', '10.10.1.21', 'Mozilla/5.0 Procurement Workstation', '2025-08-03 09:00:00+07'),
    (8, '20250000-0000-0000-0001-000000000007', 'internal', 'approve', 'rfq_award', '20250000-0000-0000-0011-000000000003', '{"status":"evaluation"}', '{"status":"awarded","winner":"PT MEP Sinergi Indonesia"}', '10.10.4.10', 'Mozilla/5.0 Executive Workstation', '2025-08-27 16:00:00+07'),
    (9, '20250000-0000-0000-0001-000000000001', 'internal', 'create', 'contract', '20250000-0000-0000-0022-000000000001', null, '{"contract_number":"CTR-2025-0001","status":"active"}', '10.10.1.21', 'Mozilla/5.0 Procurement Workstation', '2025-09-08 09:00:00+07'),
    (10, '20250000-0000-0000-0001-000000000008', 'internal', 'receive', 'grn', '20250000-0000-0000-0025-000000000003', null, '{"quality_status":"accepted_with_deviation"}', '10.10.2.41', 'Mozilla/5.0 Site Tablet', '2025-11-25 16:00:00+07'),
    (11, '20250000-0000-0000-0001-000000000009', 'internal', 'resolve', 'fraud_flag', '20250000-0000-0000-0027-000000000102', '{"status":"open"}', '{"status":"resolved"}', '10.10.5.20', 'Mozilla/5.0 Audit Workstation', '2025-12-08 15:00:00+07'),
    (12, '20250000-0000-0000-0001-000000000001', 'internal', 'publish', 'rfq', '20250000-0000-0000-0011-000000000005', '{"status":"draft"}', '{"status":"published"}', '10.10.1.21', 'Mozilla/5.0 Procurement Workstation', '2026-01-20 09:00:00+07'),
    (13, '20250000-0000-0000-0001-000000000007', 'internal', 'approve', 'direct_appointment_override', '20250000-0000-0000-0013-000000000301', '{"status":"pending"}', '{"status":"approved"}', '10.10.4.10', 'Mozilla/5.0 Executive Workstation', '2026-02-22 16:00:00+07'),
    (14, '20250000-0000-0000-0001-000000000001', 'internal', 'issue', 'purchase_order', '20250000-0000-0000-0020-000000000004', '{"status":"draft"}', '{"status":"issued"}', '10.10.1.21', 'Mozilla/5.0 Procurement Workstation', '2026-03-08 16:30:00+07'),
    (15, '20250000-0000-0000-0001-000000000004', 'internal', 'verify', 'progress_claim', '20250000-0000-0000-0024-000000000103', '{"status":"submitted"}', '{"status":"qs_verified"}', '10.10.2.31', 'Mozilla/5.0 QS Workstation', '2026-05-17 09:00:00+07'),
    (16, '20250000-0000-0000-0001-000000000002', 'internal', 'publish', 'rfq', '20250000-0000-0000-0011-000000000008', '{"status":"draft"}', '{"status":"published"}', '10.10.1.22', 'Mozilla/5.0 Procurement Workstation', '2026-05-20 09:00:00+07')
)
INSERT INTO audit_logs (
  id, actor_id, actor_type, action, object_type, object_id, before_state,
  after_state, ip_address, user_agent, created_at
)
SELECT
  ('20250000-0000-0000-0030-' || lpad(n::text, 12, '0'))::uuid,
  actor_id,
  actor_type,
  action,
  object_type,
  object_id,
  before_state,
  after_state,
  ip_address,
  user_agent,
  created_at
FROM audit_seed
ON CONFLICT (id, created_at) DO UPDATE SET
  actor_id = EXCLUDED.actor_id,
  actor_type = EXCLUDED.actor_type,
  action = EXCLUDED.action,
  object_type = EXCLUDED.object_type,
  object_id = EXCLUDED.object_id,
  before_state = EXCLUDED.before_state,
  after_state = EXCLUDED.after_state,
  ip_address = EXCLUDED.ip_address,
  user_agent = EXCLUDED.user_agent;

-- Normalize legacy seed data that may already exist from earlier local test scripts.
-- These rows are not deleted; they are turned into plausible historical/business records
-- so list pages do not show disconnected demo leftovers.
UPDATE users
SET first_name = CASE email
    WHEN 'ahmad.procurement@eprocurement.local' THEN 'Ahmad'
    WHEN 'budi.pm@eprocurement.local' THEN 'Budi'
    WHEN 'dewi.qs@eprocurement.local' THEN 'Dewi'
    WHEN 'eko.finance@eprocurement.local' THEN 'Eko'
    WHEN 'fitri.evaluator@eprocurement.local' THEN 'Fitri'
    ELSE first_name
  END,
  last_name = CASE email
    WHEN 'ahmad.procurement@eprocurement.local' THEN 'Hidayat'
    WHEN 'budi.pm@eprocurement.local' THEN 'Santoso'
    WHEN 'dewi.qs@eprocurement.local' THEN 'Lestari'
    WHEN 'eko.finance@eprocurement.local' THEN 'Prasetyo'
    WHEN 'fitri.evaluator@eprocurement.local' THEN 'Rahayu'
    ELSE last_name
  END,
  status = 'active',
  created_at = CASE email
    WHEN 'ahmad.procurement@eprocurement.local' THEN '2025-01-06 08:10:00+07'::timestamptz
    WHEN 'budi.pm@eprocurement.local' THEN '2025-01-06 08:15:00+07'::timestamptz
    WHEN 'dewi.qs@eprocurement.local' THEN '2025-01-06 08:20:00+07'::timestamptz
    WHEN 'eko.finance@eprocurement.local' THEN '2025-01-06 08:25:00+07'::timestamptz
    WHEN 'fitri.evaluator@eprocurement.local' THEN '2025-01-06 08:30:00+07'::timestamptz
    ELSE created_at
  END,
  updated_at = '2026-05-20 09:00:00+07'
WHERE email IN (
  'ahmad.procurement@eprocurement.local',
  'budi.pm@eprocurement.local',
  'dewi.qs@eprocurement.local',
  'eko.finance@eprocurement.local',
  'fitri.evaluator@eprocurement.local'
);

WITH legacy_user_roles(email, role_name) AS (
  VALUES
    ('ahmad.procurement@eprocurement.local', 'procurement_staff'),
    ('budi.pm@eprocurement.local', 'project_manager'),
    ('dewi.qs@eprocurement.local', 'quantity_surveyor'),
    ('eko.finance@eprocurement.local', 'finance_staff'),
    ('fitri.evaluator@eprocurement.local', 'technical_evaluator')
)
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM legacy_user_roles seed
JOIN users u ON u.email = seed.email
JOIN roles r ON r.name = seed.role_name
ON CONFLICT DO NOTHING;

UPDATE projects
SET start_date = CASE project_code
    WHEN 'PRJ2026001' THEN '2026-06-01'::date
    WHEN 'PRJ2026002' THEN '2026-08-01'::date
    WHEN 'PRJ2026003' THEN '2026-10-01'::date
    ELSE start_date
  END,
  end_date = CASE project_code
    WHEN 'PRJ2026001' THEN '2028-12-31'::date
    WHEN 'PRJ2026002' THEN '2027-12-31'::date
    WHEN 'PRJ2026003' THEN '2029-06-30'::date
    ELSE end_date
  END,
  status = CASE project_code
    WHEN 'PRJ2026001' THEN 'active'
    WHEN 'PRJ2026002' THEN 'active'
    WHEN 'PRJ2026003' THEN 'draft'
    ELSE status
  END,
  created_at = CASE project_code
    WHEN 'PRJ2026001' THEN '2026-01-20 09:00:00+07'::timestamptz
    WHEN 'PRJ2026002' THEN '2026-02-15 09:00:00+07'::timestamptz
    WHEN 'PRJ2026003' THEN '2026-03-10 09:00:00+07'::timestamptz
    ELSE created_at
  END,
  updated_at = '2026-05-20 09:00:00+07'
WHERE project_code IN ('PRJ2026001', 'PRJ2026002', 'PRJ2026003');

WITH legacy_wbs(id, project_code, code, name, level, created_at) AS (
  VALUES
    ('20250000-0000-0000-0031-000000000001'::uuid, 'PRJ2026001', '1.0', 'Preconstruction and Permits', 1, '2026-01-21 09:00:00+07'::timestamptz),
    ('20250000-0000-0000-0031-000000000002'::uuid, 'PRJ2026001', '2.0', 'Structure and Facade', 1, '2026-01-21 09:10:00+07'),
    ('20250000-0000-0000-0031-000000000003'::uuid, 'PRJ2026001', '3.0', 'MEP and Fit Out', 1, '2026-01-21 09:20:00+07'),
    ('20250000-0000-0000-0031-000000000004'::uuid, 'PRJ2026002', '1.0', 'Site Infrastructure', 1, '2026-02-16 09:00:00+07'),
    ('20250000-0000-0000-0031-000000000005'::uuid, 'PRJ2026002', '2.0', 'Housing Structure', 1, '2026-02-16 09:10:00+07'),
    ('20250000-0000-0000-0031-000000000006'::uuid, 'PRJ2026002', '3.0', 'Community Facilities', 1, '2026-02-16 09:20:00+07'),
    ('20250000-0000-0000-0031-000000000007'::uuid, 'PRJ2026003', '1.0', 'Concept Design and Tender Prep', 1, '2026-03-11 09:00:00+07'),
    ('20250000-0000-0000-0031-000000000008'::uuid, 'PRJ2026003', '2.0', 'Main Works Planning', 1, '2026-03-11 09:10:00+07')
)
INSERT INTO wbs (id, project_id, parent_id, code, name, level, created_at)
SELECT seed.id, p.id, null, seed.code, seed.name, seed.level, seed.created_at
FROM legacy_wbs seed
JOIN projects p ON p.project_code = seed.project_code
ON CONFLICT (project_id, code) DO UPDATE SET
  name = EXCLUDED.name,
  level = EXCLUDED.level;

WITH legacy_cost_codes(id, project_code, code, name, category, created_at) AS (
  VALUES
    ('20250000-0000-0000-0032-000000000001'::uuid, 'PRJ2026001', 'SRV-DESIGN', 'Design and Permit Consultant', 'Consultant', '2026-01-21 10:00:00+07'::timestamptz),
    ('20250000-0000-0000-0032-000000000002'::uuid, 'PRJ2026001', 'MAT-FACADE', 'Facade and Aluminium Works', 'Material', '2026-01-21 10:10:00+07'),
    ('20250000-0000-0000-0032-000000000003'::uuid, 'PRJ2026001', 'SRV-MEP', 'MEP Main Works', 'Subcontractor', '2026-01-21 10:20:00+07'),
    ('20250000-0000-0000-0032-000000000004'::uuid, 'PRJ2026002', 'SRV-INFRA', 'Estate Infrastructure Works', 'Subcontractor', '2026-02-16 10:00:00+07'),
    ('20250000-0000-0000-0032-000000000005'::uuid, 'PRJ2026002', 'MAT-CONC', 'Ready Mix and Precast', 'Material', '2026-02-16 10:10:00+07'),
    ('20250000-0000-0000-0032-000000000006'::uuid, 'PRJ2026002', 'SRV-LAND', 'Landscape and Facilities', 'Subcontractor', '2026-02-16 10:20:00+07'),
    ('20250000-0000-0000-0032-000000000007'::uuid, 'PRJ2026003', 'SRV-DESIGN', 'Design Development Consultant', 'Consultant', '2026-03-11 10:00:00+07'),
    ('20250000-0000-0000-0032-000000000008'::uuid, 'PRJ2026003', 'SRV-TENDER', 'Tender Support and QS Estimate', 'Consultant', '2026-03-11 10:10:00+07')
)
INSERT INTO cost_codes (id, project_id, code, name, category, created_at)
SELECT seed.id, p.id, seed.code, seed.name, seed.category, seed.created_at
FROM legacy_cost_codes seed
JOIN projects p ON p.project_code = seed.project_code
ON CONFLICT (project_id, code) DO UPDATE SET
  name = EXCLUDED.name,
  category = EXCLUDED.category;

WITH legacy_budget(id, project_code, wbs_code, cost_code, original_budget, approved_budget, revised_budget, committed_cost, actual_cost, forecast_final_cost, is_locked, created_at) AS (
  VALUES
    ('20250000-0000-0000-0033-000000000001'::uuid, 'PRJ2026001', '1.0', 'SRV-DESIGN', 1850000000, 1850000000, 1850000000, 620000000, 280000000, 1850000000, true, '2026-01-22 09:00:00+07'::timestamptz),
    ('20250000-0000-0000-0033-000000000002'::uuid, 'PRJ2026001', '2.0', 'MAT-FACADE', 24800000000, 24800000000, 24800000000, 0, 0, 24800000000, false, '2026-01-22 09:10:00+07'),
    ('20250000-0000-0000-0033-000000000003'::uuid, 'PRJ2026001', '3.0', 'SRV-MEP', 36500000000, 36500000000, 36500000000, 0, 0, 36500000000, false, '2026-01-22 09:20:00+07'),
    ('20250000-0000-0000-0033-000000000004'::uuid, 'PRJ2026002', '1.0', 'SRV-INFRA', 11200000000, 11200000000, 11200000000, 2200000000, 450000000, 11200000000, true, '2026-02-17 09:00:00+07'),
    ('20250000-0000-0000-0033-000000000005'::uuid, 'PRJ2026002', '2.0', 'MAT-CONC', 8700000000, 8700000000, 8700000000, 0, 0, 8700000000, false, '2026-02-17 09:10:00+07'),
    ('20250000-0000-0000-0033-000000000006'::uuid, 'PRJ2026002', '3.0', 'SRV-LAND', 3200000000, 3200000000, 3200000000, 0, 0, 3200000000, false, '2026-02-17 09:20:00+07'),
    ('20250000-0000-0000-0033-000000000007'::uuid, 'PRJ2026003', '1.0', 'SRV-DESIGN', 2950000000, 2950000000, 2950000000, 0, 0, 2950000000, false, '2026-03-12 09:00:00+07'),
    ('20250000-0000-0000-0033-000000000008'::uuid, 'PRJ2026003', '1.0', 'SRV-TENDER', 950000000, 950000000, 950000000, 0, 0, 950000000, false, '2026-03-12 09:10:00+07')
)
INSERT INTO budget_lines (
  id, project_id, wbs_id, cost_code_id, original_budget, approved_budget,
  revised_budget, committed_cost, actual_cost, forecast_final_cost, is_locked,
  locked_at, created_at, updated_at
)
SELECT
  seed.id,
  p.id,
  w.id,
  cc.id,
  seed.original_budget,
  seed.approved_budget,
  seed.revised_budget,
  seed.committed_cost,
  seed.actual_cost,
  seed.forecast_final_cost,
  seed.is_locked,
  CASE WHEN seed.is_locked THEN seed.created_at + interval '2 days' ELSE null END,
  seed.created_at,
  '2026-05-20 09:00:00+07'
FROM legacy_budget seed
JOIN projects p ON p.project_code = seed.project_code
JOIN wbs w ON w.project_id = p.id AND w.code = seed.wbs_code
JOIN cost_codes cc ON cc.project_id = p.id AND cc.code = seed.cost_code
ON CONFLICT (project_id, wbs_id, cost_code_id) DO UPDATE SET
  original_budget = EXCLUDED.original_budget,
  approved_budget = EXCLUDED.approved_budget,
  revised_budget = EXCLUDED.revised_budget,
  committed_cost = EXCLUDED.committed_cost,
  actual_cost = EXCLUDED.actual_cost,
  forecast_final_cost = EXCLUDED.forecast_final_cost,
  is_locked = EXCLUDED.is_locked,
  locked_at = EXCLUDED.locked_at,
  updated_at = EXCLUDED.updated_at;

WITH legacy_plan(id, project_code, plan_name, fiscal_year, status, approved_by, approved_at, locked_at, created_by, created_at, updated_at) AS (
  VALUES
    ('20250000-0000-0000-0034-000000000001'::uuid, 'PRJ2026001', 'Procurement Plan 2026 - Apartemen Mewah Jakarta Selatan', 2026, 'approved', '20250000-0000-0000-0001-000000000007'::uuid, '2026-02-01 15:00:00+07'::timestamptz, null::timestamptz, '20250000-0000-0000-0001-000000000001'::uuid, '2026-01-25 09:00:00+07'::timestamptz, '2026-02-01 15:00:00+07'::timestamptz),
    ('20250000-0000-0000-0034-000000000002'::uuid, 'PRJ2026002', 'Procurement Plan 2026 - Perumahan Green Valley Tangerang', 2026, 'approved', '20250000-0000-0000-0001-000000000007'::uuid, '2026-03-01 15:00:00+07', null, '20250000-0000-0000-0001-000000000001', '2026-02-20 09:00:00+07', '2026-03-01 15:00:00+07'),
    ('20250000-0000-0000-0034-000000000003'::uuid, 'PRJ2026003', 'Procurement Plan 2026 Draft - Office Tower BSD City', 2026, 'draft', null, null, null, '20250000-0000-0000-0001-000000000001', '2026-03-15 09:00:00+07', '2026-05-20 09:00:00+07')
)
INSERT INTO procurement_plans (id, project_id, plan_name, fiscal_year, status, approved_by, approved_at, locked_at, created_by, created_at, updated_at)
SELECT seed.id, p.id, seed.plan_name, seed.fiscal_year, seed.status, seed.approved_by, seed.approved_at, seed.locked_at, seed.created_by, seed.created_at, seed.updated_at
FROM legacy_plan seed
JOIN projects p ON p.project_code = seed.project_code
ON CONFLICT (id) DO UPDATE SET
  plan_name = EXCLUDED.plan_name,
  fiscal_year = EXCLUDED.fiscal_year,
  status = EXCLUDED.status,
  approved_by = EXCLUDED.approved_by,
  approved_at = EXCLUDED.approved_at,
  locked_at = EXCLUDED.locked_at,
  updated_at = EXCLUDED.updated_at;

WITH legacy_package(id, plan_id, package_code, description, wbs_id, cost_code_id, budget_line_id, estimated_value, procurement_route, risk_level, planned_rfq_date, planned_po_date, planned_delivery_date, status, created_at) AS (
  VALUES
    ('20250000-0000-0000-0035-000000000001'::uuid, '20250000-0000-0000-0034-000000000001'::uuid, 'PKG-APS-DES-001', 'Design permit consultant continuation for apartment project.', '20250000-0000-0000-0031-000000000001'::uuid, '20250000-0000-0000-0032-000000000001'::uuid, '20250000-0000-0000-0033-000000000001'::uuid, 620000000, 'simple_rfq', 'low', '2026-02-10'::date, '2026-03-01'::date, '2026-06-01'::date, 'in_progress', '2026-02-01 16:00:00+07'::timestamptz),
    ('20250000-0000-0000-0035-000000000002'::uuid, '20250000-0000-0000-0034-000000000001'::uuid, 'PKG-APS-FCD-001', 'Facade aluminium and glazing package preparation.', '20250000-0000-0000-0031-000000000002'::uuid, '20250000-0000-0000-0032-000000000002'::uuid, '20250000-0000-0000-0033-000000000002'::uuid, 24000000000, 'formal_tender', 'high', '2026-07-10', '2026-08-15', '2027-01-30', 'planned', '2026-02-01 16:10:00+07'),
    ('20250000-0000-0000-0035-000000000003'::uuid, '20250000-0000-0000-0034-000000000002'::uuid, 'PKG-GVT-INF-001', 'Estate infrastructure early works for Green Valley.', '20250000-0000-0000-0031-000000000004'::uuid, '20250000-0000-0000-0032-000000000004'::uuid, '20250000-0000-0000-0033-000000000004'::uuid, 2200000000, 'competitive_rfq', 'medium', '2026-03-12', '2026-04-05', '2026-08-01', 'in_progress', '2026-03-01 16:00:00+07'),
    ('20250000-0000-0000-0035-000000000004'::uuid, '20250000-0000-0000-0034-000000000003'::uuid, 'PKG-OTB-DES-001', 'Office tower design development and QS estimate package.', '20250000-0000-0000-0031-000000000007'::uuid, '20250000-0000-0000-0032-000000000007'::uuid, '20250000-0000-0000-0033-000000000007'::uuid, 2950000000, 'competitive_rfq', 'medium', '2026-06-10', '2026-07-05', '2026-09-30', 'planned', '2026-03-15 16:00:00+07')
)
INSERT INTO procurement_packages (
  id, plan_id, package_code, description, wbs_id, cost_code_id, budget_line_id,
  estimated_value, procurement_route, risk_level, planned_rfq_date, planned_po_date,
  planned_delivery_date, status, created_at, updated_at
)
SELECT
  seed.id, seed.plan_id, seed.package_code, seed.description, seed.wbs_id, seed.cost_code_id, seed.budget_line_id,
  seed.estimated_value, seed.procurement_route, seed.risk_level, seed.planned_rfq_date, seed.planned_po_date,
  seed.planned_delivery_date, seed.status, seed.created_at, '2026-05-20 09:00:00+07'
FROM legacy_package seed
JOIN procurement_plans plan ON plan.id = seed.plan_id
JOIN wbs ON wbs.id = seed.wbs_id
JOIN cost_codes cost_code ON cost_code.id = seed.cost_code_id
JOIN budget_lines budget_line ON budget_line.id = seed.budget_line_id
ON CONFLICT (plan_id, package_code) DO UPDATE SET
  description = EXCLUDED.description,
  estimated_value = EXCLUDED.estimated_value,
  procurement_route = EXCLUDED.procurement_route,
  risk_level = EXCLUDED.risk_level,
  planned_rfq_date = EXCLUDED.planned_rfq_date,
  planned_po_date = EXCLUDED.planned_po_date,
  planned_delivery_date = EXCLUDED.planned_delivery_date,
  status = EXCLUDED.status,
  updated_at = EXCLUDED.updated_at;

WITH legacy_vendor_catalog(vendor_name, category, subcategory, name, brand, specification, unit, price, internal_category) AS (
  VALUES
    ('PT Baja Konstruksi Indonesia', 'Steel', 'Rebar', 'Besi Beton D19 SNI', 'BKI Steel', 'SNI 2052:2017, length 12m, mill certificate included', 'batang', 180000, 'Reinforcement Steel'),
    ('PT Semen Nusantara', 'Cement', 'PCC', 'Semen PCC 50kg', 'Semen Nusantara', 'Portland composite cement bag 50kg, SNI', 'sak', 67000, 'Cement'),
    ('CV Mitra Elektrik', 'Electrical', 'Cable', 'Kabel NYY 4x16mm', 'Mitra Cable', 'Copper cable NYY 4 core 16mm2', 'meter', 96000, 'Electrical Cable'),
    ('PT Aluminium Perkasa', 'Facade', 'Aluminium', 'Aluminium Profile Powder Coated', 'AluPerkasa', 'Profile aluminium facade powder coated 80 micron', 'kg', 78000, 'Facade Material'),
    ('PT Pipa Jaya Mandiri', 'Plumbing', 'Pipe', 'Pipa PPR PN20', 'Pipa Jaya', 'PPR pipe PN20 hot/cold water application', 'meter', 54000, 'Plumbing Material')
),
numbered_catalog AS (
  SELECT row_number() OVER (ORDER BY vendor_name, name) AS rn, legacy_vendor_catalog.*
  FROM legacy_vendor_catalog
)
INSERT INTO catalog_materials (
  id, vendor_id, category, subcategory, name, brand, specification, unit,
  indicative_price, currency, price_validity_days, status, unspsc_code,
  internal_category, approved_by, approved_at, created_at, updated_at
)
SELECT
  ('20250000-0000-0000-0036-' || lpad(rn::text, 12, '0'))::uuid,
  v.id,
  category,
  subcategory,
  name,
  brand,
  specification,
  unit,
  price,
  'IDR',
  30,
  'approved',
  null,
  internal_category,
  '20250000-0000-0000-0001-000000000002'::uuid,
  '2026-05-10 10:00:00+07',
  '2026-05-09 09:00:00+07',
  '2026-05-10 10:00:00+07'
FROM numbered_catalog seed
JOIN vendors v ON v.vendor_name = seed.vendor_name
ON CONFLICT (id) DO UPDATE SET
  category = EXCLUDED.category,
  subcategory = EXCLUDED.subcategory,
  name = EXCLUDED.name,
  brand = EXCLUDED.brand,
  specification = EXCLUDED.specification,
  unit = EXCLUDED.unit,
  indicative_price = EXCLUDED.indicative_price,
  status = EXCLUDED.status,
  approved_by = EXCLUDED.approved_by,
  approved_at = EXCLUDED.approved_at,
  updated_at = EXCLUDED.updated_at;

COMMIT;
