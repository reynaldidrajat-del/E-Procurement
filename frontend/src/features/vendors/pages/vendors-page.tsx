import { useNavigate, useParams } from 'react-router-dom';
import { VendorList } from '../components/vendor-list';
import { VendorDetailPage } from './vendor-detail-page';
import type { Vendor } from '../types';

export function VendorsPage() {
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();

  const handleViewVendor = (vendor: Vendor) => {
    navigate(`/vendors/${vendor.id}`);
  };

  if (id) {
    return <VendorDetailPage />;
  }

  return (
    <div className="w-full">
      <VendorList onViewVendor={handleViewVendor} />
    </div>
  );
}
