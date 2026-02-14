"use client";

import { useState, useMemo } from "react";
import { WorkspaceOrgUnit, User } from "@/lib/types";

interface OrgUnitTreeProps {
  orgUnits: WorkspaceOrgUnit[];
  onUnitSelect?: (unit: WorkspaceOrgUnit) => void;
  selectedUnitId?: string;
  showUserCount?: boolean;
}

interface TreeNode extends WorkspaceOrgUnit {
  children: TreeNode[];
  level: number;
}

export function OrgUnitTree({
  orgUnits,
  onUnitSelect,
  selectedUnitId,
  showUserCount = true
}: OrgUnitTreeProps) {
  const [expandedNodes, setExpandedNodes] = useState<Set<string>>(new Set());
  const [searchQuery, setSearchQuery] = useState("");

  // Build hierarchical tree structure
  const treeData = useMemo(() => {
    const nodeMap = new Map<string, TreeNode>();
    const rootNodes: TreeNode[] = [];

    // First pass: create all nodes
    orgUnits.forEach(unit => {
      nodeMap.set(unit.id, {
        ...unit,
        children: [],
        level: 0
      });
    });

    // Second pass: build parent-child relationships
    orgUnits.forEach(unit => {
      const node = nodeMap.get(unit.id)!;

      if (unit.parent_org_unit_id && nodeMap.has(unit.parent_org_unit_id)) {
        const parent = nodeMap.get(unit.parent_org_unit_id)!;
        parent.children.push(node);
        node.level = parent.level + 1;
      } else {
        rootNodes.push(node);
      }
    });

    // Sort children alphabetically at each level
    const sortNodes = (nodes: TreeNode[]) => {
      nodes.sort((a, b) => a.name.localeCompare(b.name));
      nodes.forEach(node => sortNodes(node.children));
    };

    sortNodes(rootNodes);
    return rootNodes;
  }, [orgUnits]);

  // Filter tree based on search query
  const filteredTreeData = useMemo(() => {
    if (!searchQuery) return treeData;

    const matchesSearch = (node: TreeNode): boolean => {
      const query = searchQuery.toLowerCase();
      return (
        node.name.toLowerCase().includes(query) ||
        node.org_unit_path.toLowerCase().includes(query)
      );
    };

    const filterTree = (nodes: TreeNode[]): TreeNode[] => {
      return nodes.reduce((acc, node) => {
        const nodeMatches = matchesSearch(node);
        const filteredChildren = filterTree(node.children);

        if (nodeMatches || filteredChildren.length > 0) {
          acc.push({
            ...node,
            children: filteredChildren
          });
        }

        return acc;
      }, [] as TreeNode[]);
    };

    return filterTree(treeData);
  }, [treeData, searchQuery]);

  const toggleExpanded = (nodeId: string) => {
    const newExpanded = new Set(expandedNodes);
    if (newExpanded.has(nodeId)) {
      newExpanded.delete(nodeId);
    } else {
      newExpanded.add(nodeId);
    }
    setExpandedNodes(newExpanded);
  };

  const handleNodeClick = (unit: WorkspaceOrgUnit) => {
    if (onUnitSelect) {
      onUnitSelect(unit);
    }
  };

  const renderTreeNode = (node: TreeNode): React.ReactNode => {
    const isExpanded = expandedNodes.has(node.id);
    const hasChildren = node.children.length > 0;
    const isSelected = selectedUnitId === node.id;
    const userCount = node.users?.length || 0;

    return (
      <div key={node.id} className="select-none">
        {/* Node row */}
        <div
          className={`flex items-center py-2 px-2 rounded cursor-pointer transition-colors ${
            isSelected
              ? "bg-blue-100 border border-blue-300"
              : "hover:bg-gray-50 border border-transparent"
          }`}
          style={{ paddingLeft: `${node.level * 24 + 8}px` }}
          onClick={() => handleNodeClick(node)}
        >
          {/* Expand/Collapse Button */}
          <div className="w-6 h-6 flex items-center justify-center">
            {hasChildren ? (
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  toggleExpanded(node.id);
                }}
                className="w-4 h-4 flex items-center justify-center rounded hover:bg-gray-200 transition-colors"
              >
                <svg
                  className={`w-3 h-3 text-gray-600 transition-transform ${
                    isExpanded ? "rotate-90" : ""
                  }`}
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
              <div className="w-4 h-4"></div>
            )}
          </div>

          {/* Org Unit Icon */}
          <div className="w-6 h-6 flex items-center justify-center mr-2">
            <svg
              className="w-4 h-4 text-gray-500"
              fill="currentColor"
              viewBox="0 0 20 20"
            >
              <path
                fillRule="evenodd"
                d="M4 4a2 2 0 012-2h8a2 2 0 012 2v12a2 2 0 01-2 2H6a2 2 0 01-2-2V4zm2 0v12h8V4H6z"
                clipRule="evenodd"
              />
              <path d="M8 6h4v2H8V6zM8 10h4v2H8v-2z" />
            </svg>
          </div>

          {/* Node Content */}
          <div className="flex-1 min-w-0">
            <div className="flex items-center justify-between">
              <div className="flex-1 min-w-0">
                <h4 className={`text-sm font-medium truncate ${
                  isSelected ? "text-blue-900" : "text-gray-900"
                }`}>
                  {node.name}
                </h4>
                <p className={`text-xs truncate ${
                  isSelected ? "text-blue-700" : "text-gray-500"
                }`}>
                  {node.org_unit_path}
                </p>
              </div>

              {/* User Count */}
              {showUserCount && (
                <div className={`flex items-center space-x-1 ml-2 ${
                  isSelected ? "text-blue-700" : "text-gray-500"
                }`}>
                  <svg className="w-3 h-3" fill="currentColor" viewBox="0 0 20 20">
                    <path d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  <span className="text-xs font-medium">{userCount}</span>
                </div>
              )}

              {/* Status Indicator */}
              <div className={`w-2 h-2 rounded-full ml-2 ${
                node.is_active ? "bg-green-500" : "bg-gray-400"
              }`} />
            </div>
          </div>
        </div>

        {/* Children */}
        {hasChildren && isExpanded && (
          <div>
            {node.children.map(child => renderTreeNode(child))}
          </div>
        )}
      </div>
    );
  };

  const getAllNodeIds = (nodes: TreeNode[]): string[] => {
    return nodes.reduce((acc, node) => {
      acc.push(node.id);
      acc.push(...getAllNodeIds(node.children));
      return acc;
    }, [] as string[]);
  };

  const expandAll = () => {
    const allNodeIds = getAllNodeIds(filteredTreeData);
    setExpandedNodes(new Set(allNodeIds));
  };

  const collapseAll = () => {
    setExpandedNodes(new Set());
  };

  const totalOrgUnits = orgUnits.length;
  const activeOrgUnits = orgUnits.filter(unit => unit.is_active).length;

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-2xl font-bold text-gray-900">Organizational Units</h2>
          <p className="text-sm text-gray-600 mt-1">
            {totalOrgUnits} units • {activeOrgUnits} active
          </p>
        </div>

        <div className="flex items-center space-x-2">
          <button
            onClick={expandAll}
            className="px-3 py-1 text-sm bg-gray-100 hover:bg-gray-200 rounded transition-colors"
          >
            Expand All
          </button>
          <button
            onClick={collapseAll}
            className="px-3 py-1 text-sm bg-gray-100 hover:bg-gray-200 rounded transition-colors"
          >
            Collapse All
          </button>
        </div>
      </div>

      {/* Search */}
      <div className="relative">
        <input
          type="text"
          placeholder="Search organizational units..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="w-full px-4 py-2 pr-10 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
        />
        <div className="absolute inset-y-0 right-0 flex items-center pr-3">
          <svg className="w-4 h-4 text-gray-400" fill="currentColor" viewBox="0 0 20 20">
            <path fillRule="evenodd" d="M8 4a4 4 0 100 8 4 4 0 000-8zM2 8a6 6 0 1110.89 3.476l4.817 4.817a1 1 0 01-1.414 1.414l-4.816-4.816A6 6 0 012 8z" clipRule="evenodd" />
          </svg>
        </div>
      </div>

      {/* Tree View */}
      <div className="bg-white border border-gray-200 rounded-lg">
        {filteredTreeData.length === 0 ? (
          <div className="text-center py-12 text-gray-500">
            <svg className="mx-auto h-12 w-12 text-gray-400 mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 11H5m14-7l-7 7 7 7M5 4l7 7-7 7" />
            </svg>
            <p className="text-lg font-medium mb-2">No organizational units found</p>
            <p className="text-sm">
              {searchQuery
                ? "Try adjusting your search query"
                : "No organizational units have been synced yet"
              }
            </p>
          </div>
        ) : (
          <div className="p-2 max-h-96 overflow-y-auto">
            {filteredTreeData.map(node => renderTreeNode(node))}
          </div>
        )}
      </div>
    </div>
  );
}