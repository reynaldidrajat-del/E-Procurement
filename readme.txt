CATATAN PEMBELAJARAN DAN DIAGNOSA PROJECT E-PROCUREMENT
Tanggal analisis: 2026-05-29
Lokasi project: c:\laragon\www\E-Procurement

1. Ringkasan project

Project ini adalah aplikasi E-Procurement untuk konteks perusahaan property/developer dan proyek konstruksi. Berdasarkan dokumen README_EPROCUREMENT_PROPERTY.md, tujuan sistem bukan hanya pembelian barang, tetapi Project Procurement Control System yang menghubungkan kebutuhan proyek, WBS, cost code, budget, vendor, RFQ/tender, evaluasi, approval, PO, kontrak, progress, invoice, audit, fraud detection, dan vendor performance.

Stack aktual:
- Backend: Go, chi router, pgx, sqlc, PostgreSQL, Redis, asynq worker, S3/MinIO storage, JWT auth.
- Frontend: Vite, React 18, TypeScript, React Router, TanStack Query, React Hook Form, Zod, Tailwind CSS.
- Database: PostgreSQL dengan migrasi SQL manual di backend/migrations dan query sqlc di backend/sqlc/queries.
- Worker: backend/cmd/worker untuk notifikasi email, fraud detection, report export, document expiry check, approval SLA check, dan performance review reminder.

Catatan penting: AGENT.md menekankan Next.js, tetapi project aktual bukan Next.js. Implementasi saat ini adalah React SPA berbasis Vite.

2. Struktur utama repository

- backend/cmd/server: bootstrap API server, dependency wiring, router, middleware.
- backend/cmd/worker: background worker berbasis asynq.
- backend/internal/*: modul domain backend per fitur.
- backend/pkg/*: utilitas lintas modul seperti config, middleware, response, pagination, redis, security, storage, validator.
- backend/migrations: definisi skema database.
- backend/sqlc/queries: query SQL sumber untuk code generation.
- backend/sqlc/generated: hasil generate sqlc.
- frontend/src/app: routing aplikasi.
- frontend/src/components: shared layout dan komponen UI.
- frontend/src/features: modul fitur frontend.
- frontend/src/lib: API client, auth/RBAC, utilities.
- frontend/src/providers: provider global untuk auth dan TanStack Query.

3. Alur bisnis hulu ke hilir

Alur bisnis yang dibangun dapat dibaca sebagai berikut:

1. User, role, permission
   Sistem dimulai dari users, roles, permissions, user_roles, role_permissions, login_history. User dapat berupa internal atau vendor. Role internal mewakili procurement, project, finance, legal, auditor, management, dan lain-lain. Role vendor mewakili vendor admin/sales/finance/technical.

2. Project control baseline
   Project dibuat dengan project_code, name, periode, status, dan created_by. Di bawah project ada WBS, cost_codes, dan budget_lines. Budget line mengikat project, WBS, cost code, original/approved/revised budget, committed_cost, actual_cost, forecast_final_cost, dan status lock.

3. Vendor onboarding
   Vendor melakukan register, verifikasi email, melengkapi profile, kontak, rekening bank, dokumen legal, lalu submit. Internal dapat mengubah status vendor melalui lifecycle: draft, submitted, under_review, registered, qualified, preferred, restricted, suspended, blacklisted. Vendor juga memiliki katalog material dan service.

4. Procurement planning
   Procurement plan dibuat per project. Di dalamnya ada procurement packages yang mengikat WBS, cost code, budget_line, estimated_value, procurement_route, risk_level, target RFQ date, target PO date, dan status.

5. Purchase request
   Project user membuat PR dengan project, WBS, cost code, budget line, kebutuhan, prioritas, required date, dan line items. PR disubmit, dicek budget, lalu bisa approved/rejected dan masuk procurement queue.

6. RFQ/tender
   RFQ dibuat dari project/package/PR, membawa procurement route, scope of work, deadline, bid validity, evaluation method, bobot teknis/komersial, sealed bidding, dan minimum vendor. Vendor diundang melalui rfq_vendors. Sistem mendukung clarification, addendum, route override, dan fewer-vendors override.

7. Bid submission
   Vendor submit bid untuk RFQ. Bid menyimpan technical_response, commercial_response, total price, unit price per item, revision, status draft/submitted/withdrawn/locked, dan bid revisions. Struktur sudah menyiapkan field terenkripsi untuk sealed bid.

8. Evaluation dan normalization
   Evaluasi teknis/komersial disimpan pada evaluations dan eval_scores. Normalization adjustments dipakai untuk menyamakan basis penawaran agar perbandingan vendor adil.

9. Approval workflow
   Approval matrix menentukan object_type, project, min/max amount, procurement route, dan step approver role. Approval request dan approval steps mencatat status approval, approver, delegate, SLA deadline, reason, dan decision.

10. Award, PO, dan kontrak
   Purchase order dibuat dengan vendor, project, RFQ optional, budget line, terms, line items, total value, tax, status lifecycle, issued_at, acknowledged_at, dan cancellation reason. Kontrak dibuat untuk vendor/project dengan contract value, type, start/end date, status, milestones, variation orders, legal reviewer, dan audit trail.

11. Delivery/progress
   GRN mencatat penerimaan barang terhadap PO dan po_line_items. Progress claim mencatat progress kontrak, periode, retention, deductions, QS verification, dan PM approval.

12. Invoice dan payment tracking
   Invoice dapat terkait PO atau contract. Sistem menyimpan invoice number, vendor, amount, tax, due date, status, match_status, verified_by, payment_status, dan paid_at. Ada service matching untuk verifikasi invoice terhadap PO/GRN/kontrak/progress.

13. Audit, notification, fraud, performance
   Audit log dipartisi bulanan tahun 2026 dan mencatat actor, action, object, old/new values, IP, user agent, dan request id. Notification menyimpan event per user. Fraud flags dan exceptions mendukung exception reporting seperti single bidder, direct appointment, split PO, repeated winner, dan vendor risk. Performance reviews menjadi dasar vendor performance.

4. Peta database inti

Migrasi berisi tabel utama berikut:
- Security dan user: roles, permissions, users, user_roles, role_permissions, login_history, api_keys.
- Project dan budget: projects, wbs, cost_codes, budget_lines.
- Vendor: vendors, vendor_contacts, vendor_bank_accounts, vendor_documents.
- File: files.
- Planning: procurement_plans, procurement_packages.
- PR: purchase_requests, pr_line_items.
- RFQ: rfqs, rfq_items, rfq_vendors, rfq_clarifications, rfq_addendums, rfq_route_overrides, rfq_fewer_vendors_overrides.
- Bid: bids, bid_items, bid_revisions, bid_clarifications.
- Evaluation: evaluations, eval_scores, normalization_adjustments.
- Approval: approval_matrix, approval_matrix_steps, approval_requests, approval_steps.
- PO: purchase_orders, po_line_items.
- Contract: contracts, contract_milestones, variation_orders.
- Delivery: grns, grn_line_items, progress_claims.
- Invoice: invoices.
- Audit/notification: audit_logs plus partisi bulanan 2026, notifications, notification_preferences.
- Risk/performance: fraud_flags, performance_reviews, sod_actions.
- Catalog: catalog_materials, catalog_services.

Relasi hulu-hilir yang paling penting:
- users -> projects/procurement_plans/purchase_requests/rfqs/approval/audit.
- projects -> wbs/cost_codes/budget_lines.
- budget_lines -> procurement_packages/purchase_requests/purchase_orders.
- purchase_requests -> rfqs.
- rfqs -> rfq_items/rfq_vendors/bids/evaluations/normalization.
- vendors -> bids/purchase_orders/contracts/invoices/catalog/performance/fraud.
- purchase_orders -> po_line_items/grns/invoices/performance.
- contracts -> milestones/variation_orders/progress_claims/invoices/performance.

5. Arsitektur backend

Backend memakai pola relatif konsisten:
- handler.go untuk HTTP boundary, parsing request, validation, dan response.
- service.go untuk business logic dan transition.
- repository.go untuk akses database lewat sqlc atau raw pgx.
- service_test.go untuk unit test per modul.

Server bootstrap berada di backend/cmd/server/main.go. Di sana semua repository, service, handler, middleware, dan route di-wire secara manual.

Middleware global:
- RequestID
- Recovery
- RequestLogger
- CORS
- SecurityHeaders
- InputSanitizer
- CSRF
- rateLimitMiddleware
- Auth middleware untuk route protected
- Audit middleware setelah auth

Catatan: Ada file backend/pkg/middleware/rate_limit.go yang sudah mendukung Redis, tetapi di backend/cmd/server/main.go masih ada TODO Redis-backed rate limiting pada rateLimitMiddleware. Perlu dipastikan middleware mana yang benar-benar aktif di runtime.

6. Arsitektur frontend

Frontend memakai feature-oriented structure yang cukup baik:
- app/App.tsx mengatur route public, vendor portal, dan protected dashboard.
- app/routes.tsx melakukan lazy loading page.
- providers/auth-provider.tsx menjaga session user.
- lib/api/client.ts membuat axios instance, token injection, dan refresh interceptor.
- features/* berisi hooks, pages, components, schemas, dan types.

TanStack Query sudah dipakai untuk server state. Form dan validasi memakai React Hook Form dan Zod pada banyak fitur.

7. Hasil verifikasi teknis

Perintah yang dijalankan:
- Backend: go test ./...
- Frontend: npm run build

Hasil:
- Backend test lulus untuk semua package yang memiliki test.
- Frontend TypeScript build dan Vite production build lulus.

Kesimpulan: codebase saat ini bisa dikompilasi dan unit test backend lulus, tetapi masih ada gap runtime dan kontrak API yang tidak tertangkap oleh build/test.

8. Temuan utama dan diagnosa

8.1 Critical: kontrak auth frontend-backend belum konsisten penuh

Backend LoginResponse memakai snake_case:
- access_token
- refresh_token
- expires_in
- token_type
- mfa_required
- mfa_token
- user.first_name
- user.last_name
- user.user_type

Frontend memiliki dua jalur login:
- features/auth/hooks/use-login.ts sudah memetakan snake_case backend.
- providers/auth-provider.tsx masih mengharapkan shape nested camelCase: data.tokens.accessToken, data.tokens.refreshToken, data.requiresMfa.

Refresh interceptor di frontend/src/lib/api/client.ts juga mengirim { refreshToken } dan mengharapkan accessToken/refreshToken, sedangkan backend RefreshRequest mengharapkan refresh_token dan RefreshResponse mengembalikan access_token/refresh_token.

Impact:
- Login dari form khusus mungkin berhasil.
- AuthProvider.login dan token refresh otomatis berisiko gagal.
- Session refresh setelah access token expired akan gagal karena payload dan response shape mismatch.

8.2 Critical: frontend memanggil /auth/me tetapi backend belum punya route

AuthProvider memanggil GET /auth/me saat page load untuk restore session. Auth handler hanya mendaftarkan:
- POST /auth/login
- POST /auth/mfa/verify
- POST /auth/refresh
- POST /auth/logout

Impact:
- Setelah refresh browser, frontend akan clear token dan user harus login ulang.
- Pengalaman session persistence rusak.

8.3 High: banyak frontend hook memakai endpoint yang belum ada di backend

Contoh gap yang terlihat:
- GET /vendors dan GET /vendors/:id dipakai frontend, tetapi backend vendors handler hanya register, verify-email, profile update, contacts/bank/documents add, submit, status update.
- GET /rfqs dan GET /rfqs/:id dipakai frontend, tetapi backend rfq handler hanya create dan sub-route per RFQ untuk vendor/items/publish/clarification/addendum/override.
- GET /purchase-requests dipakai frontend, backend hanya POST /purchase-requests, GET /purchase-requests/queue, dan GET /purchase-requests/:id.
- GET /invoices dipakai frontend, backend invoices handler hanya POST /invoices dan GET /invoices/:id.
- GET /grn dan GET /progress-claims dipakai frontend, backend delivery handler hanya POST list root dan GET by id atau by contract/PO tidak lengkap untuk list umum.
- GET /permissions dipakai frontend users/use-roles.ts, tetapi users handler tidak mendaftarkan /permissions.
- Approval delegates endpoint dipakai frontend, tetapi approval handler tidak terlihat mendaftarkan /approvals/delegates.
- Notifications mark all read endpoint /notifications/read-all dipakai frontend, tetapi backend hanya list, preferences, update preferences, dan PATCH /notifications/{id}/read.
- Catalog frontend memakai GET /catalog dan GET /catalog/:itemId, backend hanya GET /catalog/search dan approve/reject.

Impact:
- Build lulus tetapi banyak halaman akan error 404/405 saat dipakai.
- User-facing readiness belum setara dengan cakupan UI.

8.4 High: response pagination backend dan frontend tidak sama

Backend response.Paginated mengembalikan:
- success
- data
- meta: { page, per_page, total, total_pages, next_cursor, prev_cursor }

Frontend PaginatedResponse mengharapkan:
- success
- data
- pagination: { page, pageSize, totalItems, totalPages, hasNext, hasPrevious }

Impact:
- Halaman list yang memakai PaginatedResponse dapat gagal membaca metadata.
- Beberapa halaman mungkin masih tampil jika hanya memakai data, tetapi pagination/filtering tidak reliable.

8.5 High: snake_case vs camelCase masih tidak distandarkan

Backend API mayoritas snake_case. Frontend domain types banyak memakai camelCase. Beberapa hook sudah melakukan mapping manual, sebagian masih langsung return response.data.data. Ini menimbulkan bug sporadis antar halaman.

Rekomendasi: pilih satu strategi tegas:
- Backend tetap snake_case dan frontend wajib punya adapter per feature.
- Atau backend mengeluarkan camelCase khusus untuk frontend contract.

Untuk kondisi project saat ini, adapter frontend lebih aman karena tidak mengubah kontrak backend yang sudah luas.

8.6 High: placeholder uuid.Nil masih ada pada flow bisnis

Ditemukan penggunaan uuid.Nil yang berisiko pada area berikut:
- backend/internal/budgets/handler.go RequestBudgetRevision masih mengisi RequestedBy = uuid.Nil.
- backend/internal/orders/service.go IssuePO memanggil CheckBudgetAvailability dengan uuid.Nil untuk WBS dan cost code.
- Beberapa context helper mengembalikan uuid.Nil untuk error path, perlu dipastikan tidak masuk DB sebagai foreign key.

Impact:
- Potensi foreign key violation.
- Audit dan approval bisa kehilangan user identity.
- Budget check bisa tidak akurat jika validator butuh WBS/cost code valid.

8.7 High: RBAC backend belum terlihat diterapkan granular

Auth middleware dipasang untuk protected route, tetapi route-level permission middleware belum tampak konsisten dipasang di backend/cmd/server/main.go. Ada users/rbac_middleware.go, tetapi tidak terlihat di-wire ke masing-masing route.

Impact:
- Jika service/handler tidak melakukan check permission sendiri, semua user authenticated bisa mengakses endpoint protected yang tidak seharusnya.
- Ini berisiko besar untuk e-procurement karena ada approval, vendor status, PO, invoice, contract, dan audit log.

8.8 Medium: config development berisi secret default

backend/config/config.yaml berisi password database, MinIO access/secret, JWT secret, refresh secret, dan bid seal key default.

Impact:
- Aman untuk lokal jika tidak dipakai produksi, tetapi harus dipastikan tidak menjadi config production.
- Perlu environment variable override dan validasi startup yang menolak secret default saat environment production.

8.9 Medium: login history IP handling masih rawan IPv6

Laporan TESTING_REPORT.md menyebut error non-blocking untuk ip "[::1]" terhadap PostgreSQL inet. Handler extractIP memotong RemoteAddr dengan LastIndex ":" yang rawan untuk IPv6.

Rekomendasi: gunakan net.SplitHostPort dan net.ParseIP, lalu normalisasi tanpa bracket.

8.10 Medium: route publik vendor register terdaftar dua kali

Di backend/cmd/server/main.go ada r.Post("/vendors/register", vendorsHandler.Register) pada public route. Di dalam protected group, vendorsHandler.RegisterRoutes juga mendaftarkan POST /vendors/register, tetapi protected karena berada dalam group auth.

Impact:
- Tidak selalu rusak, tetapi membingungkan dokumentasi route.
- Lebih bersih jika RegisterRoutes dipisah menjadi public dan protected routes.

8.11 Medium: audit log route sudah benar di backend, tetapi naming perlu distandarkan

Backend memakai /audit-logs. Frontend page route memakai /audit untuk halaman dan hook memakai /audit-logs untuk API. Ini masih wajar, tetapi TESTING_REPORT.md lama menyebut /audit missing. Dokumentasi API perlu menyebut endpoint aktual /audit-logs.

8.12 Medium: file upload dan virus scanning masih perlu validasi production readiness

File service punya noopVirusScanner pada server bootstrap. Untuk production, scanning harus diganti implementasi nyata atau fitur karantina harus jelas.

8.13 Medium: catalog repository memakai dedicated acquired connection

backend/cmd/server/main.go melakukan pool.Acquire untuk catalog repository dan menahan connection sampai server shutdown. Ini bisa bekerja, tetapi kurang ideal dibanding repository memakai pool agar tidak mengunci satu koneksi sepanjang lifetime.

8.14 Medium: audit hook, notification hook, fraud hook terlihat belum benar-benar wired ke service mutation

Server membuat auditHooks, notifHooks, fraudHooks, lalu hanya disimpan ke blank identifier. Komentar menyebut registered via side effects, tetapi perlu diverifikasi apakah benar ada subscription/side effect. Jika tidak, mutasi bisnis tidak otomatis mencatat audit/notifikasi/fraud detection.

8.15 Medium: approval workflow dan PR approval ada potensi jalur ganda

Ada approval engine generik, tetapi purchase request handler juga punya endpoint ApprovePR/RejectPR langsung. Perlu keputusan desain:
- semua object bisnis wajib lewat approval engine, atau
- beberapa object punya approval sederhana sendiri.

Untuk procurement control, jalur ganda bisa membuat audit dan segregation of duties tidak konsisten.

8.16 Low/Medium: project_code validation terlalu ketat

TESTING_REPORT.md menyebut project_code memakai alphanum sehingga PRJ-2026-001 tidak valid. Untuk proyek property, kode dengan dash sangat umum. Sebaiknya gunakan regex eksplisit seperti huruf, angka, dash, underscore, slash jika bisnis mengizinkan.

9. Kesesuaian proses bisnis vs implementasi

Yang sudah kuat:
- Domain dan database mencakup hampir semua proses procurement end-to-end.
- Struktur modul backend cukup rapi dan test coverage unit tersebar di banyak domain.
- Database sudah mengikat budget, WBS, cost code, PR, RFQ, PO, contract, invoice.
- RFQ mendukung route procurement, sealed bidding, two-envelope melalui bobot teknis/komersial, clarification, addendum, dan override.
- Audit, notification, fraud, performance sudah tersedia sebagai domain.
- Frontend sudah feature-oriented dan memakai tool yang tepat: React Query, RHF, Zod.

Yang belum matang:
- Kontrak API belum konsisten lintas frontend-backend.
- Beberapa UI sudah dibuat lebih jauh daripada backend route yang tersedia.
- RBAC/permission enforcement perlu dibuat eksplisit.
- Session restore dan refresh token belum reliable.
- Cross-cutting hook audit/notification/fraud perlu dibuktikan aktif.
- Endpoint list/detail untuk modul inti belum lengkap.
- Config dan secret management belum production-ready.

10. Prioritas rekomendasi perbaikan

Priority 1 - blocker runtime:
1. Tambahkan GET /auth/me di backend dan mapping user response sesuai frontend.
2. Perbaiki refresh token contract di frontend: kirim refresh_token dan baca access_token/refresh_token.
3. Samakan AuthProvider.login dengan backend snake_case atau pakai satu hook login saja.
4. Buat adapter response paginated di frontend agar meta backend menjadi pagination frontend.
5. Implement endpoint list/detail yang dipakai route utama frontend: vendors, rfqs, purchase-requests, invoices, grn, progress-claims, permissions, catalog.

Priority 2 - security dan governance:
1. Terapkan RBAC middleware per route atau per route group.
2. Pastikan vendor user hanya bisa mengakses vendor_id miliknya.
3. Ganti uuid.Nil placeholder dengan user ID dari auth context.
4. Validasi production secret pada startup.
5. Normalisasi IP address dengan net.SplitHostPort dan net.ParseIP.
6. Ganti noopVirusScanner untuk production atau dokumentasikan mode quarantine dengan jelas.

Priority 3 - proses bisnis:
1. Konsolidasikan approval langsung di PR dengan approval engine generik.
2. Pastikan budget check memakai budget_line_id langsung atau key project/WBS/cost_code yang valid.
3. Pastikan PO committed cost dan invoice actual cost tidak double count.
4. Pastikan sealed bid benar-benar tidak membuka harga sebelum bid_opening_time.
5. Pastikan audit log otomatis dibuat untuk semua mutasi penting.

Priority 4 - kualitas maintainability:
1. Pisahkan route public/protected untuk vendor handler.
2. Buat API contract document per endpoint.
3. Buat frontend API adapter layer per feature untuk snake_case/camelCase.
4. Tambahkan integration test HTTP untuk endpoint yang dipakai frontend.
5. Tambahkan e2e test minimal: login, restore session, project, budget, PR, RFQ, vendor invite, PO, invoice.

11. Catatan testing sebelumnya

TESTING_REPORT.md mencatat 52 skenario E2E dengan 46 OK dan 6 FAIL. Bug yang sudah disebut fixed:
- CSRF memblokir JWT request.
- Project creation memakai uuid.Nil sebagai created_by.
- Login response mismatch.
- Sidebar kosong untuk super_admin.
- Notifications hook crash karena response shape.
- Purchase Orders hook crash karena response shape.

Endpoint yang saat laporan itu masih missing sebagian besar masih terlihat relevan dari pembacaan source, terutama list endpoint untuk vendors, rfqs, purchase-requests, invoices, grn, catalog, auth/me, approval history/delegates.

12. Kesimpulan

Project ini punya model domain yang ambisius dan cukup lengkap untuk procurement property end-to-end. Database dan pembagian modul backend sudah menggambarkan proses bisnis dari hulu ke hilir dengan baik. Namun kesiapan aplikasi sebagai produk masih terhambat oleh kontrak frontend-backend yang belum stabil, beberapa endpoint yang belum lengkap, session/auth refresh yang belum konsisten, dan enforcement security/RBAC yang perlu dibuat eksplisit.

Status teknis saat analisis:
- Backend unit tests: lulus.
- Frontend production build: lulus.
- Risiko utama: runtime API mismatch, missing endpoint, session restore gagal, permission enforcement, dan placeholder identity pada beberapa flow.

Rekomendasi utama: sebelum menambah fitur baru, stabilkan API contract dan auth/session flow, lalu lengkapi endpoint list/detail yang sudah dipakai frontend. Setelah itu lanjutkan ke hardening RBAC, audit, approval, dan budget control.

14. Pembaruan perbaikan aplikasi pada 2026-05-29

14.1 Referensi best practice e-procurement yang dipakai

Perbaikan diarahkan mengikuti prinsip umum e-procurement yang menekankan traceability hulu-hilir, transparansi, kompetisi, kontrol approval, audit trail, dan keterhubungan data antar tahap.

Referensi utama:
- Open Contracting Data Standard (OCDS): proses kontrak dipetakan dari planning, tender, award, contract, sampai implementation. Ini relevan dengan struktur project ini yang sudah punya procurement plan, RFQ, bid/evaluation, PO/contract, GRN/progress, invoice, dan audit.
- World Bank e-GP/procurement guidance: e-procurement sebaiknya meningkatkan transparency, mengurangi corruption risk, memiliki system features yang terukur, dan terintegrasi dengan procurement/financial management.

Implikasi untuk project:
- UI tidak boleh hanya menjadi form input, tetapi harus menjaga continuity data dari project budget sampai pembayaran.
- Setiap list/detail utama harus dapat dibuka tanpa 404 karena procurement user perlu visibility terhadap status pipeline.
- Approval, audit, vendor eligibility, sealed bid, dan budget control adalah fungsi kontrol, bukan fitur opsional.

14.2 Perbaikan API contract dan session

Perbaikan yang sudah dilakukan:
- Menambahkan endpoint protected GET /api/v1/auth/me untuk session restore.
- Backend auth response sekarang mengirim role, permission, dan vendor_id agar frontend dapat melakukan RBAC dan vendor portal mapping.
- Frontend AuthProvider sekarang membaca response login/me/refresh dari backend snake_case.
- Refresh token interceptor frontend sekarang mengirim refresh_token dan membaca access_token/refresh_token.
- Frontend API client menambahkan alias camelCase terhadap response JSON snake_case tanpa menghapus key asli.
- Response pagination backend meta otomatis dimapping ke pagination di frontend.

Impact:
- Refresh browser tidak lagi otomatis memutus session hanya karena /auth/me tidak ada.
- Risiko bug sporadis akibat snake_case/camelCase berkurang.
- Halaman list lebih aman membaca pagination.

14.3 Endpoint list/detail yang dilengkapi

Backend endpoint yang sudah ditambahkan atau diperbaiki:
- GET /api/v1/vendors
- GET /api/v1/vendors/{id}
- GET /api/v1/rfqs
- GET /api/v1/rfqs/{id}
- GET /api/v1/rfqs/{id}/vendors
- GET /api/v1/rfqs/{id}/clarifications
- GET /api/v1/rfqs/{id}/addendums
- POST /api/v1/rfqs/{id}/vendors sekarang menerima vendor_id tunggal atau vendor_ids array.
- GET /api/v1/purchase-requests
- GET /api/v1/purchase-requests/{id}/items
- GET /api/v1/invoices
- GET /api/v1/grn
- GET /api/v1/progress-claims
- GET /api/v1/permissions
- PATCH /api/v1/notifications/read-all
- GET /api/v1/catalog
- GET /api/v1/catalog/{itemId}
- GET /api/v1/vendors/{id}/catalog/materials
- DELETE /api/v1/vendors/{id}/catalog/materials/{itemId}
- GET /api/v1/vendors/{id}/catalog/services
- DELETE /api/v1/vendors/{id}/catalog/services/{itemId}

Impact:
- Banyak halaman frontend yang sebelumnya berpotensi 404/405 sekarang punya endpoint backend yang sesuai.
- Katalog vendor dan katalog internal sekarang punya list/detail/delete dasar.
- Nullable timestamp catalog seperti approved_at dan rejected_at diperbaiki agar tidak gagal scan saat masih NULL.

14.4 Perbaikan notifikasi dan delivery

Perbaikan yang sudah dilakukan:
- Notification preferences frontend memakai key backend yang benar: in_app_enabled dan email_enabled.
- Mark all notifications as read ditambahkan di backend.
- List GRN dan progress claim ditambahkan untuk menutup kebutuhan halaman delivery.
- Warning lint unused state di DeliveryPage diperbaiki.

14.5 Perbaikan developer experience

Perbaikan yang sudah dilakukan:
- Menambahkan frontend/eslint.config.js untuk ESLint 9 flat config.
- npm run lint sekarang berjalan. Saat ini hanya tersisa warning Fast Refresh karena auth-provider mengekspor hook dan component/context dalam satu file.
- npm run build frontend lulus.
- go test ./... backend lulus.

14.6 Status verifikasi setelah perbaikan

Perintah yang dijalankan:
- backend: go test ./...
- frontend: npm run build
- frontend: npm run lint

Hasil:
- Backend: semua test lulus.
- Frontend build: lulus.
- Frontend lint: lulus dengan 1 warning non-blocking terkait react-refresh/only-export-components di auth-provider.tsx.
- Frontend dev server dapat dijalankan di http://127.0.0.1:3001.

Catatan verifikasi UI:
- Browser in-app dan Playwright tidak tersedia di environment ini, dan tidak ada browser headless di PATH, sehingga screenshot otomatis tidak bisa dilakukan.
- Review source UI menunjukkan struktur dashboard operational masih cukup utilitarian dan sesuai untuk aplikasi procurement: sidebar navigation, tabel/list, filter, status badge, modal, dan card untuk unit data.
- Saran UX berikutnya adalah memperkuat empty state, inline validation, status timeline per dokumen, dan audit trail panel di detail PR/RFQ/PO/Invoice agar user procurement dapat memahami posisi proses tanpa membuka banyak halaman.

14.7 Risiko tersisa setelah fase perbaikan ini

Masih perlu ditangani pada fase hardening berikutnya:
- Approval delegates masih belum punya implementasi backend/database khusus, sementara frontend sudah menyiapkan UI hooks.
- Approval history masih perlu endpoint eksplisit berbasis object_id agar tidak bergantung pada pending approvals.
- GET /files untuk daftar attachment PR masih belum tersedia; upload/download sudah ada.
- RBAC granular per route belum terlihat konsisten di semua route protected.
- Beberapa flow masih perlu audit user identity penuh, terutama area yang sebelumnya memakai uuid.Nil.
- Config development masih memuat secret default; production startup sebaiknya menolak default secret.
- Perlu test integrasi API contract end-to-end dengan database seed agar gap runtime tidak hanya tertangkap manual.
