import { expect, type Route, test } from '@playwright/test';

const projectId = '11111111-1111-1111-1111-111111111111';
const projectWithoutWbsId = '12121212-1212-1212-1212-121212121212';
const wbsId = '22222222-2222-2222-2222-222222222222';
const costCodeId = '33333333-3333-3333-3333-333333333333';
const budgetLineId = '44444444-4444-4444-4444-444444444444';
const masterMaterialId = 'cccccccc-cccc-cccc-cccc-cccccccccccc';
const intakeId = '77777777-7777-7777-7777-777777777777';
const prId = '99999999-9999-9999-9999-999999999999';
const rfqId = 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb';

const fakeUser = {
  id: 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa',
  email: 'superadmin@eprocurement.local',
  first_name: 'Super',
  last_name: 'Admin',
  user_type: 'internal',
  roles: ['super_admin'],
  permissions: ['*:*'],
};

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    window.localStorage.setItem('access_token', 'smoke-access-token');
    window.localStorage.setItem('refresh_token', 'smoke-refresh-token');
  });
  await page.route('**/api/v1/**', mockApiRoute);
});

const protectedRoutes = [
  { path: '/', heading: 'Dashboard' },
  { path: '/projects', heading: 'Projects' },
  { path: '/procurement-plan', heading: 'Procurement Plans' },
  { path: '/intake', heading: 'Guided Intake' },
  { path: '/purchase', heading: 'Purchase Workspace' },
  { path: '/purchase-requests', heading: 'Purchase Requests' },
  { path: '/rfq', heading: 'RFQ' },
  { path: '/rfq/create', heading: 'New RFQ' },
  { path: `/rfq/${rfqId}`, heading: 'RFQ-2026-0001' },
  { path: '/sourcing', heading: 'Strategic Sourcing' },
  { path: '/evaluation', heading: 'Evaluation' },
  { path: '/approval', heading: 'Approvals' },
  { path: '/orders', heading: 'Purchase Orders' },
  { path: '/contracts', heading: 'Contracts' },
  { path: '/clm', heading: 'Contract Lifecycle' },
  { path: '/delivery', heading: 'Delivery' },
  { path: '/invoices', heading: 'Invoices' },
  { path: '/finance', heading: 'Finance Integration' },
  { path: '/vendors', heading: 'Vendor Management' },
  { path: '/vendor-performance', heading: 'Vendor Performance' },
  { path: '/reports', heading: 'Reports' },
  { path: '/control-tower', heading: 'Spend Control Tower' },
  { path: '/platform', heading: 'Enterprise Hardening' },
  { path: '/automation', heading: 'Workflow Automation' },
  { path: '/data-platform', heading: 'Data Platform' },
  { path: '/master/materials', heading: 'Master Materials' },
  { path: '/integrations', heading: 'Integrations' },
  { path: '/audit', heading: 'Audit Log' },
  { path: '/users', heading: 'Users' },
  { path: '/roles', heading: 'Roles' },
  { path: '/notifications', heading: 'Notifications' },
];

for (const route of protectedRoutes) {
  test(`loads ${route.path} without a blank route`, async ({ page }) => {
    const consoleErrors: string[] = [];
    page.on('console', (message) => {
      if (message.type() === 'error') {
        consoleErrors.push(message.text());
      }
    });

    await page.goto(route.path);
    await expect(page.getByRole('heading', { name: route.heading, exact: false }).first()).toBeVisible();
    await expect(page.getByText('Something went wrong')).toHaveCount(0);
    expect(consoleErrors).toEqual([]);
  });
}

test('guided intake policy check and save flow works with mocked API', async ({ page }) => {
  await page.goto('/intake');

  await page.getByLabel('Project').selectOption(projectId);
  await page.getByLabel('WBS').selectOption(wbsId);
  await page.getByLabel('Cost Code').selectOption(costCodeId);
  await page.getByLabel('Category').fill('Concrete');
  await page.getByLabel('Title').fill('Concrete supply for Tower A');
  await page.getByLabel('Required Date').fill('2026-07-20');
  await page.getByLabel('Estimated Amount').fill('50000000');
  await page.getByLabel(/Material specification/).fill('K-350 ready mix concrete');
  await page.getByLabel(/Delivery location/).fill('Tower A site');

  await page.getByRole('button', { name: 'Check Policy' }).click();
  await expect(page.getByText('Route:')).toBeVisible();
  await expect(page.getByText('competitive_rfq')).toBeVisible();

  await page.getByRole('button', { name: 'Save Intake' }).click();
  await expect(page.getByText(/Intake request saved/)).toBeVisible();
});

test('project detail handles empty WBS tree and missing budget without crashing', async ({ page }) => {
  const pageErrors: string[] = [];
  page.on('pageerror', (error) => {
    pageErrors.push(error.message);
  });

  await page.goto(`/projects/${projectWithoutWbsId}`);

  await expect(page.getByRole('heading', { name: 'Empty WBS Project', exact: false }).first()).toBeVisible();
  await expect(page.getByText('Something went wrong')).toHaveCount(0);
  await expect(page.getByText('Project budget has not been created yet')).toBeVisible();
  await page.getByRole('button', { name: 'WBS', exact: true }).click();
  await expect(page.getByText('No WBS nodes yet. Create a root WBS node to get started.')).toBeVisible();
  await expect(page.getByText('Create WBS nodes first to manage BOQ lines.')).toBeVisible();
  expect(pageErrors).toEqual([]);
});

test('add BOQ line uses master material data', async ({ page }) => {
  await page.goto(`/projects/${projectId}`);

  await expect(page.getByRole('heading', { name: 'Tower A Development', exact: false }).first()).toBeVisible();
  await page.getByRole('button', { name: 'WBS', exact: true }).click();
  await page.getByRole('button', { name: 'Add BOQ Line', exact: true }).click();

  await page.getByLabel('Master Material', { exact: true }).selectOption(masterMaterialId);

  await expect(page.getByLabel('Item Description')).toHaveValue('Ready-mix concrete K-350');
  await expect(page.getByLabel('Unit', { exact: true })).toHaveValue('m3');
  await expect(page.getByLabel('Category', { exact: true })).toHaveValue('material');
  await page.getByLabel('Quantity').fill('12');
  await page.getByLabel('Unit Price (IDR)').fill('900000');
  await page.getByRole('button', { name: 'Add Line' }).click();
  await expect(page.getByRole('heading', { name: 'Add BOQ Line' })).toHaveCount(0);
});

test('guided intake converts submitted request to purchase request with mocked API', async ({ page }) => {
  await page.goto('/intake');

  await page.getByRole('button', { name: 'Convert to PR' }).first().click();
  await expect(page.getByText(/Converted to purchase request PR-2026-0001/)).toBeVisible();
});

async function mockApiRoute(route: Route) {
  const request = route.request();
  const url = new URL(request.url());
  const path = url.pathname.replace('/api/v1', '');

  if (path === '/auth/me') {
    return fulfill(route, fakeUser);
  }

  if (path === '/projects/budget-overview') {
    return fulfill(route, sampleProjectBudgetOverview());
  }

  if (path === '/projects') {
    return fulfillList(route, [
      {
        id: projectId,
        project_code: 'PRJ-001',
        name: 'Tower A Development',
        location: 'Jakarta',
        start_date: '2026-01-10',
        end_date: '2026-12-20',
        status: 'active',
        created_by: fakeUser.id,
        total_budget: 100_000_000,
        contingency_percentage: 5,
        currency: 'IDR',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
    ]);
  }

  if (path === `/projects/${projectId}`) {
    return fulfill(route, {
      id: projectId,
      project_code: 'PRJ-001',
      name: 'Tower A Development',
      location: 'Jakarta',
      start_date: '2026-01-10',
      end_date: '2026-12-20',
      status: 'active',
      created_by: fakeUser.id,
      total_budget: 100_000_000,
      contingency_percentage: 5,
      currency: 'IDR',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    });
  }

  if (path === `/projects/${projectWithoutWbsId}`) {
    return fulfill(route, {
      id: projectWithoutWbsId,
      project_code: 'PRJ-EMPTY',
      name: 'Empty WBS Project',
      location: 'Jakarta',
      start_date: '2026-01-10',
      end_date: '2026-12-20',
      status: 'active',
      created_by: fakeUser.id,
      total_budget: 0,
      contingency_percentage: 0,
      currency: 'IDR',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    });
  }

  if (path === `/projects/${projectId}/wbs`) {
    return fulfill(route, [
      {
        id: wbsId,
        project_id: projectId,
        code: '1.01',
        name: 'Structure',
        level: 1,
        children: [],
        created_at: new Date().toISOString(),
      },
    ]);
  }

  if (path === `/projects/${projectWithoutWbsId}/wbs`) {
    return fulfill(route, null);
  }

  if (path === `/projects/${projectId}/cost-codes`) {
    return fulfill(route, [
      {
        id: costCodeId,
        project_id: projectId,
        code: 'STR-001',
        name: 'Concrete',
        category: 'Concrete',
        created_at: new Date().toISOString(),
      },
    ]);
  }

  if (path === `/projects/${projectId}/budget`) {
    return fulfill(route, {
      id: 'dddddddd-dddd-dddd-dddd-dddddddddddd',
      project_id: projectId,
      total_amount: 100_000_000,
      currency: 'IDR',
      version: 1,
      status: 'active',
      remaining_budget: 90_000_000,
      total_wbs_allocated: 10_000_000,
      committed_amount: 10_000_000,
      spent_amount: 0,
      pending_pr_amount: 0,
      is_overbudget: false,
      overbudget_amount: 0,
      created_by: fakeUser.id,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    });
  }

  if (path === `/projects/${projectId}/wbs/${wbsId}/boq`) {
    return fulfill(route, {
      wbs_id: wbsId,
      total_boq_value: 0,
      allocated_budget: 100_000_000,
      budget_utilization_percent: 0,
      is_over_budget: false,
      over_budget_amount: 0,
      lines: [],
    });
  }

  if (path === `/projects/${projectId}/wbs/${wbsId}/boq/lines` && request.method() === 'POST') {
    const body = JSON.parse(request.postData() ?? '{}') as { master_material_id?: string };
    if (body.master_material_id !== masterMaterialId) {
      return fulfill(route, { message: 'master_material_id is required' }, 400);
    }

    return fulfill(
      route,
      {
        id: 'eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee',
        project_id: projectId,
        wbs_id: wbsId,
        master_material_id: masterMaterialId,
        item_description: 'Ready-mix concrete K-350',
        category: 'material',
        quantity: 12,
        unit: 'm3',
        unit_price: 900_000,
        total_price: 10_800_000,
        procured_quantity: 0,
        remaining_quantity: 12,
        status: 'active',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
      201,
    );
  }

  if (path === `/projects/${projectWithoutWbsId}/budget`) {
    return fulfill(route, { message: 'Project budget not found' }, 404);
  }

  if (
    path === `/projects/${projectWithoutWbsId}/wbs/allocations` ||
    path === `/projects/${projectWithoutWbsId}/budget/timeline`
  ) {
    return fulfill(route, { message: 'Project budget not found' }, 404);
  }

  if (path === `/projects/${projectWithoutWbsId}/budgets/summary`) {
    return fulfill(route, {
      project_id: projectWithoutWbsId,
      total_original_budget: 0,
      total_approved_budget: 0,
      total_revised_budget: 0,
      total_committed_cost: 0,
      total_actual_cost: 0,
      total_forecast_final_cost: 0,
      total_available_budget: 0,
      total_forecast_variance: 0,
      total_contingency_budget: 0,
      total_unbudgeted_exposure: 0,
      budget_utilization: 0,
      contingency_reserve_ratio: 0,
      line_count: 0,
      locked_count: 0,
      unbudgeted_count: 0,
      lines: null,
    });
  }

  if (path === `/projects/${projectId}/budgets/summary`) {
    return fulfill(route, {
      project_id: projectId,
      total_original_budget: 100_000_000,
      total_approved_budget: 100_000_000,
      total_revised_budget: 100_000_000,
      total_committed_cost: 10_000_000,
      total_actual_cost: 0,
      total_forecast_final_cost: 100_000_000,
      total_available_budget: 90_000_000,
      line_count: 1,
      locked_count: 1,
      lines: [
        {
          id: budgetLineId,
          project_id: projectId,
          wbs_id: wbsId,
          cost_code_id: costCodeId,
          wbs_code: '1.01',
          cost_code_code: 'STR-001',
          original_budget: 100_000_000,
          approved_budget: 100_000_000,
          revised_budget: 100_000_000,
          committed_cost: 10_000_000,
          actual_cost: 0,
          forecast_final_cost: 100_000_000,
          available_budget: 90_000_000,
          is_locked: true,
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
        },
      ],
    });
  }

  if (path === '/intake-requests/types') {
    return fulfill(route, [
      {
        type: 'material_purchase',
        label: 'Material Purchase',
        description: 'Materials required by project delivery.',
        route_hint: 'Catalog first, then RFQ.',
        questions: [
          {
            key: 'material_specification',
            label: 'Material specification',
            type: 'textarea',
            required: true,
          },
          {
            key: 'delivery_location',
            label: 'Delivery location',
            type: 'text',
            required: true,
          },
        ],
      },
    ]);
  }

  if (path === '/intake-requests/dashboard') {
    return fulfill(route, {
      total: 0,
      draft: 0,
      submitted: 0,
      needs_revision: 0,
      converted_to_pr: 0,
      blocked: 0,
      warnings: 0,
      recent_requests: [],
      next_action_items: [],
    });
  }

  if (path === '/intake-requests/recommendations') {
    return fulfill(route, {
      catalog_items: [
        {
          id: '55555555-5555-5555-5555-555555555555',
          item_type: 'material',
          name: 'Ready Mix Concrete K-350',
          category: 'Concrete',
          vendor_id: '66666666-6666-6666-6666-666666666666',
          vendor_name: 'PT Beton Prima',
          unit: 'm3',
          indicative_price: 900000,
          currency: 'IDR',
          match_reason: 'category match',
        },
      ],
      suppliers: [],
    });
  }

  if (path === '/intake-requests/policy-check') {
    return fulfill(route, policyResult());
  }

  if (path === '/intake-requests' && request.method() === 'POST') {
    return fulfill(
      route,
      {
        id: intakeId,
        request_number: 'IR-2026-000001',
        request_type: 'material_purchase',
        project_id: projectId,
        wbs_id: wbsId,
        cost_code_id: costCodeId,
        budget_line_id: budgetLineId,
        category: 'Concrete',
        title: 'Concrete supply for Tower A',
        estimated_amount: 50_000_000,
        urgency: 'normal',
        answers: {},
        status: 'submitted',
        policy_status: 'passed',
        policy_result: policyResult(),
        created_by: fakeUser.id,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
      201,
    );
  }

  if (path === `/intake-requests/${intakeId}/convert-to-pr`) {
    return fulfill(
      route,
      {
        intake_request: {
          ...sampleIntakeRequest(),
          status: 'converted_to_pr',
          converted_pr_id: prId,
        },
        purchase_request: {
          id: prId,
          pr_number: 'PR-2026-0001',
          project_id: projectId,
          wbs_id: wbsId,
          cost_code_id: costCodeId,
          budget_line_id: budgetLineId,
          title: 'Concrete supply for Tower A',
          priority: 'normal',
          estimated_value: 50_000_000,
          status: 'draft',
          created_by: fakeUser.id,
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
        },
        submitted: false,
      },
      201,
    );
  }

  if (path === '/intake-requests') {
    return fulfill(route, [sampleIntakeRequest()]);
  }

  if (path === `/rfqs/${rfqId}`) {
    return fulfill(route, sampleRfq());
  }

  if (path === `/rfqs/${rfqId}/vendors`) {
    return fulfill(route, []);
  }

  if (path === '/reports/operational') {
    return fulfill(route, reportMetricResponse('operational'));
  }

  if (path === '/reports/executive') {
    return fulfill(route, reportMetricResponse('executive'));
  }

  if (path === '/master/materials/stats') {
    return fulfill(route, {
      total: 2,
      active: 2,
      inactive: 0,
      categories: [
        { category: 'Structure', count: 1 },
        { category: 'MEP', count: 1 },
      ],
    });
  }

  if (path === '/master/materials') {
    return fulfillList(route, [
      {
        id: masterMaterialId,
        material_code: 'MAT-STR-003',
        category: 'Structure',
        subcategory: 'Concrete',
        material_name: 'Ready-mix concrete K-350',
        specification: 'High-strength ready-mix concrete for primary structural members',
        unit: 'm3',
        default_procurement_route: 'competitive_rfq',
        lead_time_days: 5,
        criticality: 'critical',
        is_active: true,
        notes: 'Common high-rise structural concrete.',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
    ]);
  }

  if (path.startsWith('/reports/project-control/')) {
    return fulfill(route, reportMetricResponse('project-control'));
  }

  if (path === '/fraud/flags' || path === '/fraud/exceptions') {
    return fulfillList(route, []);
  }

  if (path.endsWith('/risk-score')) {
    return fulfill(route, {
      vendor_id: '66666666-6666-6666-6666-666666666666',
      vendor_name: 'PT Beton Prima',
      risk_score: 90,
      risk_level: 'low',
      parameters: {},
      weights: {},
    });
  }

  if (request.method() === 'GET') {
    return fulfillList(route, []);
  }

  return fulfill(route, {});
}

function sampleIntakeRequest() {
  return {
    id: intakeId,
    request_number: 'IR-2026-000001',
    request_type: 'material_purchase',
    project_id: projectId,
    wbs_id: wbsId,
    cost_code_id: costCodeId,
    budget_line_id: budgetLineId,
    category: 'Concrete',
    title: 'Concrete supply for Tower A',
    estimated_amount: 50_000_000,
    urgency: 'normal',
    answers: {},
    status: 'submitted',
    policy_status: 'passed',
    policy_result: policyResult(),
    created_by: fakeUser.id,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  };
}

function sampleRfq() {
  return {
    id: rfqId,
    rfq_number: 'RFQ-2026-0001',
    project_id: projectId,
    wbs_id: wbsId,
    cost_code_id: costCodeId,
    package_id: undefined,
    pr_id: prId,
    title: 'Concrete package tender',
    level: 3,
    procurement_route: 'competitive_rfq',
    scope_of_work: 'Supply ready mix concrete for Tower A structure.',
    submission_deadline: '2026-07-20T17:00:00+07:00',
    bid_validity_days: 30,
    payment_terms: 'Net 30',
    evaluation_method: 'weighted_scoring',
    technical_weight: 60,
    commercial_weight: 40,
    clarification_deadline: '2026-07-15T17:00:00+07:00',
    sealed_bidding: false,
    bid_opening_time: undefined,
    status: 'published',
    direct_appointment_justification: undefined,
    min_vendors_required: 3,
    created_by: fakeUser.id,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  };
}

function sampleProjectBudgetOverview() {
  return {
    total_projects: 1,
    active_projects: 1,
    draft_projects: 0,
    on_hold_projects: 0,
    completed_projects: 0,
    projects_without_budget: 0,
    projects_ending_soon: 0,
    critical_projects: 0,
    watch_projects: 0,
    total_original_budget: 100_000_000,
    total_approved_budget: 100_000_000,
    total_revised_budget: 100_000_000,
    total_committed_cost: 10_000_000,
    total_actual_cost: 0,
    total_forecast_final_cost: 100_000_000,
    total_available_budget: 90_000_000,
    total_forecast_variance: 0,
    total_unbudgeted_exposure: 0,
    total_contingency_budget: 5_000_000,
    budget_utilization: 10,
    contingency_reserve_ratio: 5,
    unbudgeted_exposure_ratio: 0,
    projects: [
      {
        project_id: projectId,
        project_code: 'PRJ-001',
        name: 'Tower A Development',
        location: 'Jakarta',
        start_date: '2026-01-10',
        end_date: '2026-12-20',
        status: 'active',
        currency: 'IDR',
        total_original_budget: 100_000_000,
        total_approved_budget: 100_000_000,
        total_revised_budget: 100_000_000,
        total_committed_cost: 10_000_000,
        total_actual_cost: 0,
        total_forecast_final_cost: 100_000_000,
        total_available_budget: 90_000_000,
        total_forecast_variance: 0,
        total_contingency_budget: 5_000_000,
        total_unbudgeted_exposure: 0,
        budget_utilization: 10,
        contingency_reserve_ratio: 5,
        budget_line_count: 1,
        unbudgeted_line_count: 0,
        is_ending_soon: false,
        attention_level: 'normal',
        attention_reason: '',
      },
    ],
  };
}

function policyResult() {
  return {
    status: 'passed',
    warnings: [],
    blockers: [],
    budget: {
      budget_line_id: budgetLineId,
      approved_budget: 100_000_000,
      committed_cost: 10_000_000,
      actual_cost: 0,
      available_budget: 90_000_000,
      requested_amount: 50_000_000,
      shortfall: 0,
      is_sufficient: true,
    },
    matched_package: {
      id: '88888888-8888-8888-8888-888888888888',
      package_code: 'PKG-001',
      description: 'Concrete package',
      procurement_route: 'competitive_rfq',
      estimated_value: 100_000_000,
    },
    duplicate_matches: [],
    recommended_route: 'competitive_rfq',
    required_approver: 'procurement_manager',
    recommended_actions: ['Proceed with PR conversion using the recommended route.'],
  };
}

function reportMetricResponse(type: 'operational' | 'executive' | 'project-control') {
  if (type === 'executive') {
    return {
      procurement_by_project: { value: [], available: true },
      procurement_by_category: { value: [], available: true },
      cost_savings: { value: 0, available: true },
      direct_appointment_ratio: { value: 0, available: true },
      single_bidder_ratio: { value: 0, available: true },
      vendor_concentration: { value: [], available: true },
      top10_vendors: { value: [], available: true },
      cycle_time: { value: 0, available: true },
      fraud_flags: { value: 0, available: true },
    };
  }

  if (type === 'project-control') {
    return {
      approved_budget: { value: 0, available: true },
      committed_cost: { value: 0, available: true },
      actual_cost: { value: 0, available: true },
      forecast_final_cost: { value: 0, available: true },
      budget_variance: { value: 0, available: true },
      cost_overrun_risk: { value: 0, available: true },
      schedule_variance: { value: 0, available: true },
      contract_balance: { value: 0, available: true },
      vo_value: { value: 0, available: true },
      retention_balance: { value: 0, available: true },
      invoice_aging: { value: {}, available: true },
    };
  }

  return {
    pr_pending: { value: 0, available: true },
    rfq_active: { value: 0, available: true },
    rfq_overdue: { value: 0, available: true },
    vendor_response_rate: { value: 100, available: true },
    po_pending: { value: 0, available: true },
    invoice_pending: { value: 0, available: true },
    document_expiry: { value: 0, available: true },
  };
}

async function fulfill(route: Route, data: unknown, status = 200) {
  await route.fulfill({
    status,
    headers: {
      'content-type': 'application/json',
      'x-request-id': 'smoke-test-request',
    },
    body: JSON.stringify({ success: status < 400, data }),
  });
}

async function fulfillList(route: Route, data: unknown[]) {
  await route.fulfill({
    status: 200,
    headers: {
      'content-type': 'application/json',
      'x-request-id': 'smoke-test-request',
    },
    body: JSON.stringify({
      success: true,
      data,
      meta: {
        page: 1,
        per_page: 20,
        total: data.length,
        total_pages: 1,
      },
    }),
  });
}
