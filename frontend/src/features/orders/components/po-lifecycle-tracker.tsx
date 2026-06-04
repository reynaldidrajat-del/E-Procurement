import { PO_STATUS_LABELS, PO_STATUS_SEQUENCE } from '../types';
import type { POStatus } from '../types';

interface POLifecycleTrackerProps {
  currentStatus: POStatus;
}

export function POLifecycleTracker({ currentStatus }: POLifecycleTrackerProps) {
  const isCancelled = currentStatus === 'cancelled';

  // Find the index of the current status in the sequence
  const currentIndex = PO_STATUS_SEQUENCE.indexOf(currentStatus);

  return (
    <div className="w-full">
      <h4 className="mb-3 text-sm font-medium text-secondary-700">PO Lifecycle</h4>

      {isCancelled ? (
        <div className="rounded-md border border-red-200 bg-red-50 p-3">
          <p className="text-sm font-medium text-red-800">This PO has been cancelled.</p>
        </div>
      ) : (
        <div className="flex items-center gap-1">
          {PO_STATUS_SEQUENCE.map((status, index) => {
            const isCompleted = index < currentIndex;
            const isCurrent = index === currentIndex;

            return (
              <div key={status} className="flex flex-1 flex-col items-center">
                {/* Step indicator */}
                <div className="flex w-full items-center">
                  {index > 0 && (
                    <div
                      className={`h-0.5 flex-1 ${
                        isCompleted || isCurrent
                          ? 'bg-primary-600'
                          : 'bg-secondary-200'
                      }`}
                    />
                  )}
                  <div
                    className={`flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs font-medium ${
                      isCompleted
                        ? 'bg-primary-600 text-white'
                        : isCurrent
                          ? 'border-2 border-primary-600 bg-white text-primary-600'
                          : 'border border-secondary-300 bg-white text-secondary-400'
                    }`}
                  >
                    {isCompleted ? '✓' : index + 1}
                  </div>
                  {index < PO_STATUS_SEQUENCE.length - 1 && (
                    <div
                      className={`h-0.5 flex-1 ${
                        isCompleted ? 'bg-primary-600' : 'bg-secondary-200'
                      }`}
                    />
                  )}
                </div>
                {/* Label */}
                <span
                  className={`mt-1 text-center text-xs ${
                    isCurrent
                      ? 'font-medium text-primary-700'
                      : isCompleted
                        ? 'text-secondary-600'
                        : 'text-secondary-400'
                  }`}
                >
                  {PO_STATUS_LABELS[status]}
                </span>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
