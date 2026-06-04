import { useState } from 'react';
import { Button, Badge, Input, Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui';
import { useCostCodes } from '../hooks/use-cost-codes';

interface CostCodeListProps {
  projectId: string;
  onCreateCostCode: () => void;
}

export function CostCodeList({ projectId, onCreateCostCode }: CostCodeListProps) {
  const [categoryFilter, setCategoryFilter] = useState('');
  const { data: costCodes, isLoading } = useCostCodes(projectId, categoryFilter || undefined);

  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold text-secondary-900">Cost Codes</h2>
        <Button onClick={onCreateCostCode} size="sm">
          Add Cost Code
        </Button>
      </div>

      <div className="max-w-sm">
        <Input
          placeholder="Filter by category..."
          value={categoryFilter}
          onChange={(e) => setCategoryFilter(e.target.value)}
        />
      </div>

      {!costCodes || costCodes.length === 0 ? (
        <div className="rounded-md border border-dashed border-secondary-300 p-8 text-center">
          <p className="text-sm text-secondary-500">
            No cost codes yet. Add cost codes to categorize budget items.
          </p>
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Code</TableHead>
              <TableHead>Name</TableHead>
              <TableHead>Category</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {costCodes.map((cc) => (
              <TableRow key={cc.id}>
                <TableCell className="font-mono text-sm">{cc.code}</TableCell>
                <TableCell>{cc.name}</TableCell>
                <TableCell>
                  <Badge variant="info">{cc.category}</Badge>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </div>
  );
}
