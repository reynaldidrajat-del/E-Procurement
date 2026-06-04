import { PRQueue } from '../components/pr-queue';
import type { PurchaseRequest } from '../types';

interface PRQueuePageProps {
  onSelectPR: (pr: PurchaseRequest) => void;
}

export function PRQueuePage({ onSelectPR }: PRQueuePageProps) {
  return (
    <div className="w-full">
      <PRQueue onSelectPR={onSelectPR} />
    </div>
  );
}
