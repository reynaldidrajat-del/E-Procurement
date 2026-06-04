import { useState } from 'react';
import { Button, Badge } from '@/components/ui';
import { useWBSTree } from '../hooks/use-wbs';
import type { WBSNode } from '../types';

interface WBSTreeViewProps {
  projectId: string;
  onCreateWBS: (parentId?: string) => void;
}

interface WBSTreeNodeProps {
  node: WBSNode;
  onCreateChild: (parentId: string) => void;
}

function WBSTreeNode({ node, onCreateChild }: WBSTreeNodeProps) {
  const [expanded, setExpanded] = useState(true);
  const hasChildren = node.children && node.children.length > 0;

  return (
    <div className="ml-4 border-l border-secondary-200 pl-4">
      <div className="flex items-center gap-2 py-1.5">
        {hasChildren ? (
          <button
            type="button"
            onClick={() => setExpanded(!expanded)}
            className="flex h-5 w-5 items-center justify-center rounded text-secondary-500 hover:bg-secondary-100"
            aria-label={expanded ? 'Collapse' : 'Expand'}
          >
            <svg
              className={`h-3 w-3 transition-transform ${expanded ? 'rotate-90' : ''}`}
              fill="currentColor"
              viewBox="0 0 20 20"
            >
              <path
                fillRule="evenodd"
                d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z"
                clipRule="evenodd"
              />
            </svg>
          </button>
        ) : (
          <span className="inline-block h-5 w-5" />
        )}

        <Badge variant="default">L{node.level}</Badge>
        <span className="font-mono text-sm text-secondary-600">{node.code}</span>
        <span className="text-sm text-secondary-900">{node.name}</span>

        {node.level < 5 && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => onCreateChild(node.id)}
            className="ml-auto"
          >
            + Child
          </Button>
        )}
      </div>

      {expanded && hasChildren && (
        <div>
          {node.children!.map((child) => (
            <WBSTreeNode key={child.id} node={child} onCreateChild={onCreateChild} />
          ))}
        </div>
      )}
    </div>
  );
}

export function WBSTreeView({ projectId, onCreateWBS }: WBSTreeViewProps) {
  const { data: tree, isLoading } = useWBSTree(projectId);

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
        <h2 className="text-lg font-semibold text-secondary-900">Work Breakdown Structure</h2>
        <Button onClick={() => onCreateWBS(undefined)} size="sm">
          Add Root WBS
        </Button>
      </div>

      {!tree || tree.length === 0 ? (
        <div className="rounded-md border border-dashed border-secondary-300 p-8 text-center">
          <p className="text-sm text-secondary-500">
            No WBS nodes yet. Create a root WBS node to get started.
          </p>
        </div>
      ) : (
        <div className="rounded-md border border-secondary-200 p-4">
          {tree.map((node) => (
            <WBSTreeNode key={node.id} node={node} onCreateChild={onCreateWBS} />
          ))}
        </div>
      )}

      <p className="text-xs text-secondary-400">
        Maximum hierarchy depth: 5 levels
      </p>
    </div>
  );
}
