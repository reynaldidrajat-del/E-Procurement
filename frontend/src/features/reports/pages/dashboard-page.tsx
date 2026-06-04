import { OperationalDashboard } from '../components/operational-dashboard';
import { ProcurementHealthOverview } from '../components/procurement-health-overview';
import { useProjects } from '@/features/projects/hooks/use-projects';
import { useVendors } from '@/features/vendors/hooks/use-vendors';

export function DashboardPage() {
  const { data: projectsResponse } = useProjects();
  const { data: vendorsResponse } = useVendors();

  const projects =
    projectsResponse?.data.map((project) => ({
      id: project.id,
      name: project.name,
    })) ?? [];
  const vendors =
    vendorsResponse?.data.map((vendor) => ({
      id: vendor.id,
      name: vendor.vendorName,
    })) ?? [];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>
        <p className="mt-2 text-gray-600">Operational overview for active procurement work.</p>
      </div>

      <ProcurementHealthOverview />
      <OperationalDashboard projects={projects} vendors={vendors} />
    </div>
  );
}
