import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import ReactFlow, {
  Node,
  Edge,
  useNodesState,
  useEdgesState,
  Controls,
  Background,
  BackgroundVariant,
  Handle,
  Position,
  NodeProps,
  MarkerType,
  useReactFlow,
  ReactFlowProvider,
} from 'reactflow';
import dagre from '@dagrejs/dagre';
import 'reactflow/dist/style.css';
import { Spin, Empty, Result, Switch, Select, Input, Tag, Button, Tooltip } from 'antd';
import {
  ApartmentOutlined,
  ExpandOutlined,
  SearchOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { useStore } from '../store';
import type { FlowNode as FlowNodeType, FlowResult } from '../types';
import '../bfm-flow-theme.css';

// ── Dagre layout ──────────────────────────────────────────

const DAGRE_CONFIG = {
  nodesep: 60,
  ranksep: 80,
  direction: 'TB' as const,
};

function layoutWithDagre(nodes: Node[], edges: Edge[]): Node[] {
  const g = new dagre.graphlib.Graph();
  g.setDefaultEdgeLabel(() => ({}));
  g.setGraph({ rankdir: DAGRE_CONFIG.direction, nodesep: DAGRE_CONFIG.nodesep, ranksep: DAGRE_CONFIG.ranksep });

  for (const node of nodes) {
    g.setNode(node.id, {
      width: node.data?._width || 180,
      height: node.data?._height || 56,
    });
  }
  for (const edge of edges) {
    g.setEdge(edge.source, edge.target);
  }

  dagre.layout(g);

  return nodes.map((node) => {
    const pos = g.node(node.id);
    return {
      ...node,
      position: { x: pos.x - (node.data?._width || 180) / 2, y: pos.y - (node.data?._height || 56) / 2 },
    };
  });
}

// ── Action type color mapping ─────────────────────────────

const ACTION_COLORS: Record<string, string> = {
  FC: 'var(--bfm-fc)',
  BC: 'var(--bfm-bc)',
  PROCESS: 'var(--bfm-process)',
  BO_METHOD: 'var(--bfm-bo-method)',
  EVENT: 'var(--bfm-event)',
  OrderRule: 'var(--bfm-order-rule)',
  APP: 'var(--bfm-app)',
  RELOAD_BO_FORCE: 'var(--bfm-reload)',
  RELOAD_BO: 'var(--bfm-reload)',
  RULE_CALL: 'var(--bfm-bo-method)',
  INVOKE_FILTER: 'var(--bfm-event)',
  INIT_BO: 'var(--bfm-bc)',
  FETCH: 'var(--bfm-bc)',
  NEXT: 'var(--bfm-debug)',
  END: 'var(--bfm-debug)',
  BO_CHANGE: 'var(--bfm-event)',
  DATA_CHANGE: 'var(--bfm-order-rule)',
  previous: 'var(--bfm-debug)',
  ROOT: 'var(--bfm-root)',
};

function getActionColor(actionType: string): string {
  return ACTION_COLORS[actionType] || 'var(--bfm-default)';
}

// ── Root duration context ──────────────────────────────────

const RootDurationContext = createContext<number>(1);

const SelectedNodeContext = createContext<{
  selectedNodeId: string | null;
  setSelectedNodeId: (id: string | null) => void;
}>({ selectedNodeId: null, setSelectedNodeId: () => {} });

// ── Compact FC detection ──────────────────────────────────

const COMPACT_TYPES = new Set(['FC']);

// ── Flow tree → React Flow nodes/edges ────────────────────

interface FlowNodeData {
  actionType: string;
  actionName: string;
  costTimeMs: number;
  startTime: string;
  endTime?: string;
  businessData?: string;
  hasError: boolean;
  orphaned: boolean;
  debugCount: number;
  beginEntryId: number;
  endEntryId?: number;
  childrenCount: number;
  _width: number;
  _height: number;
  _searchMatch?: boolean;
}

interface ConvertedResult {
  nodes: Node<FlowNodeData>[];
  edges: Edge[];
  hotPathNodeIds: Set<string>;
  hotPathEdgeIds: Set<string>;
}

function convertTree(
  root: FlowNodeType,
  maxDepth: number,
  searchTerm: string,
): ConvertedResult {
  const nodes: Node<FlowNodeData>[] = [];
  const edges: Edge[] = [];
  const hotPathNodeIds = new Set<string>();
  const hotPathEdgeIds = new Set<string>();

  let idCounter = 0;
  const prefix = 'fn';

  function computeHotPath(node: FlowNodeType): number {
    if (!node.children || node.children.length === 0) {
      return node.costTimeMs || 0;
    }
    let maxChildPath = 0;
    for (const child of node.children) {
      const childPath = computeHotPath(child);
      if (childPath > maxChildPath) {
        maxChildPath = childPath;
      }
    }
    return (node.costTimeMs || 0) + maxChildPath;
  }

  // Find which children are on the hot path
  function markHotPath(node: FlowNodeType): void {
    hotPathNodeIds.add(node.id || 'root');
    if (!node.children || node.children.length === 0) return;

    let maxCost = -1;
    let hotChild: FlowNodeType | null = null;
    for (const child of node.children) {
      const cost = computeHotPath(child);
      if (cost > maxCost) {
        maxCost = cost;
        hotChild = child;
      }
    }
    if (hotChild) {
      const edgeId = `${node.id || 'root'}->${hotChild.id}`;
      hotPathEdgeIds.add(edgeId);
      markHotPath(hotChild);
    }
  }

  markHotPath(root);

  function isSearchMatch(node: FlowNodeType): boolean {
    if (!searchTerm) return true;
    const q = searchTerm.toLowerCase();
    return (
      (node.actionType || '').toLowerCase().includes(q) ||
      (node.actionName || '').toLowerCase().includes(q) ||
      (node.businessData || '').toLowerCase().includes(q)
    );
  }

  function traverse(node: FlowNodeType, parentId: string | null, depth: number): void {
    const nodeId = node.id || `root`;
    const isCompact = COMPACT_TYPES.has(node.actionType) && depth > 1;

    const matchSearch = isSearchMatch(node);

    const childrenCount = node.children?.length || 0;
    const w = isCompact ? 140 : 180;
    const h = isCompact ? 28 : (node.hasError || node.orphaned ? 64 : 56);

    nodes.push({
      id: nodeId,
      type: isCompact ? 'bfmCompact' : 'bfmCard',
      data: {
        actionType: node.actionType,
        actionName: node.actionName,
        costTimeMs: node.costTimeMs,
        startTime: node.startTime,
        endTime: node.endTime,
        businessData: node.businessData,
        hasError: node.hasError,
        orphaned: node.orphaned,
        debugCount: node.debugCount,
        beginEntryId: node.beginEntryId,
        endEntryId: node.endEntryId,
        childrenCount,
        _width: w,
        _height: h,
        _searchMatch: matchSearch,
      },
      position: { x: 0, y: 0 },
    });

    if (parentId) {
      edges.push({
        id: `${parentId}->${nodeId}`,
        source: parentId,
        target: nodeId,
        type: 'smoothstep',
        animated: node.hasError,
        style: { stroke: node.hasError ? 'var(--bfm-error)' : 'var(--bfm-edge)', strokeWidth: 1.5 },
        markerEnd: { type: MarkerType.ArrowClosed, width: 10, height: 10 },
      });
    }

    // Traverse children if within depth limit
    if (node.children && depth < maxDepth) {
      for (const child of node.children) {
        traverse(child, nodeId, depth + 1);
      }
    }
  }

  traverse(root, null, 0);

  return { nodes, edges, hotPathNodeIds, hotPathEdgeIds };
}

// ── Custom node: bfmCard (standard) ───────────────────────

function BfmCardNode({ data, id }: NodeProps<FlowNodeData>) {
  const { showDetail } = useStore();
  const rootDuration = useContext(RootDurationContext);
  const { selectedNodeId } = useContext(SelectedNodeContext);
  const timeStr = data.startTime ? new Date(data.startTime).toLocaleTimeString() : '';
  const costStr = data.costTimeMs >= 1000
    ? `${(data.costTimeMs / 1000).toFixed(1)}s`
    : `${data.costTimeMs}ms`;
  const costColor = data.costTimeMs > 1000 ? '#cf1322' : data.costTimeMs < 100 ? '#52c41a' : undefined;
  const isSelected = selectedNodeId === id;
  const barWidth = Math.min(100, rootDuration > 0 ? (data.costTimeMs / rootDuration) * 100 : 0);
  const actionColor = getActionColor(data.actionType);

  return (
    <div
      className={`bfm-node-card ${data.hasError ? 'bfm-node-card--error' : ''} ${data.orphaned ? 'bfm-node-card--orphaned' : ''} ${isSelected ? 'bfm-node-card--selected' : ''}`}
      data-action={data.actionType}
      style={{
        opacity: data._searchMatch === false ? 0.2 : 1,
        ...(isSelected ? { borderColor: actionColor } : {}),
      }}
      onDoubleClick={() => {
        // Use beginEntryId to construct a minimal LogEntry for the detail drawer
        showDetail({
          id: data.beginEntryId,
          level: data.hasError ? 'ERROR' : 'INFO',
          timestamp: data.startTime,
          className: '',
          message: `${data.actionType}: ${data.actionName}`,
          rawLine: data.businessData || '',
          lineNumber: 0,
          isTracked: true,
          trackId: '',
          trackGroup: '',
          actionType: data.actionType,
          actionName: data.actionName,
          stage: 'begin',
          businessData: data.businessData,
          hasPerfData: data.costTimeMs > 0,
          costTime: data.costTimeMs,
          totalMemory: 0,
          freeMemory: 0,
        });
      }}
    >
      <Handle type="target" position={Position.Top} />
      <div className="bfm-node-header">
        <span className="bfm-action-badge" data-action={data.actionType}>
          {data.actionType}
        </span>
        <span style={{ flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
          {data.actionName || '-'}
        </span>
        <span style={{ fontWeight: 700, fontSize: 11, color: costColor, fontFamily: 'monospace', flexShrink: 0 }}>
          {costStr}
        </span>
      </div>
      <div className="bfm-node-body">
        <div className="bfm-duration-bar">
          <div
            className="bfm-duration-bar-fill"
            style={{ width: `${barWidth}%`, background: actionColor }}
          />
        </div>
        <div className="bfm-row">
          <span className="bfm-label">{timeStr}</span>
          {data.childrenCount > 0 && (
            <span style={{ color: 'var(--bfm-fc)', fontWeight: 600 }}>+{data.childrenCount}</span>
          )}
          {data.debugCount > 0 && (
            <span className="bfm-label">debug:{data.debugCount}</span>
          )}
        </div>
        {(data.orphaned || data.hasError) && (
          <div className="bfm-row" style={{ marginTop: 2 }}>
            {data.hasError && <Tag color="error" style={{ fontSize: 10, lineHeight: '14px', padding: '0 3px' }}>ERROR</Tag>}
            {data.orphaned && <Tag color="warning" style={{ fontSize: 10, lineHeight: '14px', padding: '0 3px' }}>ORPHANED</Tag>}
          </div>
        )}
      </div>
      <Handle type="source" position={Position.Bottom} />
    </div>
  );
}

// ── Custom node: bfmCompact (FC compact mode) ─────────────

function BfmCompactNode({ data, id }: NodeProps<FlowNodeData>) {
  const { selectedNodeId } = useContext(SelectedNodeContext);
  const isSelected = selectedNodeId === id;
  const costStr = data.costTimeMs >= 1000
    ? `${(data.costTimeMs / 1000).toFixed(1)}s`
    : `${data.costTimeMs}ms`;
  const costColor = data.costTimeMs > 1000 ? '#cf1322' : undefined;
  const actionColor = getActionColor(data.actionType);

  return (
    <div
      className={`bfm-node-card bfm-node-card--compact ${isSelected ? 'bfm-node-card--selected' : ''}`}
      data-action={data.actionType}
      style={{
        opacity: data._searchMatch === false ? 0.2 : 1,
        borderColor: actionColor,
        ...(isSelected ? { boxShadow: `0 0 0 1px ${actionColor}40, 0 4px 12px rgba(0,0,0,0.15)` } : {}),
      }}
    >
      <Handle type="target" position={Position.Top} />
      <div className="bfm-node-header">
        <span className="bfm-action-badge" data-action={data.actionType} style={{ fontSize: 9, padding: '0 3px' }}>
          FC
        </span>
        <span style={{ flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', fontSize: 11 }}>
          {data.actionName || '-'}
        </span>
        <span style={{ fontWeight: 600, fontSize: 10, color: costColor, fontFamily: 'monospace', flexShrink: 0 }}>
          {costStr}
        </span>
      </div>
      <Handle type="source" position={Position.Bottom} />
    </div>
  );
}

const NODE_TYPES = {
  bfmCard: BfmCardNode,
  bfmCompact: BfmCompactNode,
};

// ── Inner Flow Canvas (needs ReactFlowProvider context) ───

function FlowCanvas({ flowData }: { flowData: FlowResult }) {
  const [hotPath, setHotPath] = useState(false);
  const [maxDepth, setMaxDepth] = useState(3);
  const [searchTerm, setSearchTerm] = useState('');
  const searchTimerRef = useRef<ReturnType<typeof setTimeout>>(undefined);
  const [searchInput, setSearchInput] = useState('');
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(null);
  const { fitView } = useReactFlow();
  const canvasContainerRef = useRef<HTMLDivElement>(null);
  const rootDuration = flowData.stats.totalDurMs || 1;

  const { nodes: rawNodes, edges: rawEdges, hotPathNodeIds, hotPathEdgeIds } = useMemo(
    () => convertTree(flowData.root, maxDepth, searchTerm),
    [flowData, maxDepth, searchTerm],
  );

  // Apply hot path dimming
  const processedNodes = useMemo(() => {
    if (!hotPath) return rawNodes;
    return rawNodes.map((n) => {
      if (hotPathNodeIds.has(n.id)) return n;
      return { ...n, style: { ...n.style, opacity: 0.15 } };
    });
  }, [rawNodes, hotPath, hotPathNodeIds]);

  const processedEdges = useMemo(() => {
    return rawEdges.map((e) => {
      const isHot = hotPathEdgeIds.has(e.id);
      if (hotPath && isHot) {
        return {
          ...e,
          style: { stroke: '#ff4d4f', strokeWidth: 2.5 },
          animated: true,
        };
      }
      if (hotPath && !isHot) {
        return { ...e, style: { stroke: 'var(--bfm-edge)', strokeWidth: 0.5, opacity: 0.15 } };
      }
      return e;
    });
  }, [rawEdges, hotPath, hotPathEdgeIds]);

  // Fix 5: Check if any node matches search
  const hasSearchMatch = useMemo(() => {
    if (!searchTerm) return true;
    return rawNodes.some((n) => n.data?._searchMatch === true);
  }, [rawNodes, searchTerm]);

  const [nodes, setNodes, onNodesChange] = useNodesState(processedNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(processedEdges);

  // Re-layout when data changes
  useEffect(() => {
    const laid = layoutWithDagre(processedNodes, processedEdges);
    setNodes(laid);
    setEdges(processedEdges);
  }, [processedNodes, processedEdges, setNodes, setEdges]);

  // Depth options
  const depthOptions = useMemo(() => {
    const max = flowData.stats.maxDepth || 5;
    const opts = [];
    for (let i = 1; i <= Math.min(max, 10); i++) {
      opts.push({ value: i, label: `Depth ${i}` });
    }
    const isLarge = flowData.stats.totalNodes > 200;
    opts.push({
      value: 999,
      label: 'All',
      disabled: isLarge,
    });
    return opts;
  }, [flowData.stats]);

  const handleSearch = useCallback((value: string) => {
    setSearchInput(value);
    if (searchTimerRef.current) clearTimeout(searchTimerRef.current);
    searchTimerRef.current = setTimeout(() => {
      setSearchTerm(value);
    }, 300);
  }, []);

  const handleFitView = useCallback(() => {
    fitView({ padding: 0.15, duration: 300 });
  }, [fitView]);

  // Fix 4: Keyboard shortcuts
  useEffect(() => {
    const container = canvasContainerRef.current;
    if (!container) return;
    const handleKeyDown = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement)?.tagName?.toLowerCase();
      if (tag === 'input' || tag === 'textarea') return;
      if (e.key === 'h') {
        setHotPath((prev) => !prev);
      } else if (e.key === 'f') {
        fitView({ padding: 0.15, duration: 300 });
      } else if (e.key === 'Escape') {
        setSelectedNodeId(null);
      }
    };
    container.addEventListener('keydown', handleKeyDown);
    return () => container.removeEventListener('keydown', handleKeyDown);
  }, [fitView]);

  // Fix 2: Node click handler
  const handleNodeClick = useCallback((_event: React.MouseEvent, node: Node) => {
    setSelectedNodeId(node.id);
  }, []);

  return (
    <RootDurationContext.Provider value={rootDuration}>
      <SelectedNodeContext.Provider value={{ selectedNodeId, setSelectedNodeId }}>
        <div
          ref={canvasContainerRef}
          tabIndex={0}
          style={{ display: 'flex', flexDirection: 'column', height: '100%', outline: 'none' }}
        >
          {/* Toolbar */}
          <div className="bfm-flow-toolbar">
            <Tooltip title="Highlight critical path (H)">
              <Switch
                checkedChildren={<ThunderboltOutlined />}
                unCheckedChildren={<ThunderboltOutlined />}
                checked={hotPath}
                onChange={setHotPath}
                size="small"
              />
            </Tooltip>
            <Tooltip title="Fit to view (F)">
              <Button size="small" icon={<ExpandOutlined />} onClick={handleFitView} />
            </Tooltip>
            <Select
              size="small"
              value={maxDepth}
              onChange={setMaxDepth}
              options={depthOptions}
              style={{ width: 110 }}
            />
            <Input
              size="small"
              placeholder="Search nodes..."
              prefix={<SearchOutlined />}
              value={searchInput}
              onChange={(e) => handleSearch(e.target.value)}
              style={{ width: 180 }}
              allowClear
            />
            <span style={{ fontSize: 11, color: '#888', marginLeft: 'auto' }}>
              {flowData.stats.totalNodes} nodes
            </span>
          </div>

          {/* Canvas */}
          <div style={{ flex: 1, position: 'relative' }}>
            <ReactFlow
              nodes={nodes}
              edges={edges}
              onNodesChange={onNodesChange}
              onEdgesChange={onEdgesChange}
              onNodeClick={handleNodeClick}
              nodeTypes={NODE_TYPES}
              fitView
              fitViewOptions={{ padding: 0.15 }}
              minZoom={0.1}
              maxZoom={2}
              proOptions={{ hideAttribution: true }}
            >
              <Background variant={BackgroundVariant.Dots} gap={16} size={1} />
              <Controls showInteractive={false} />
            </ReactFlow>
            {/* Fix 5: No nodes match message */}
            {searchTerm && !hasSearchMatch && (
              <div className="bfm-no-match-message">
                No nodes match &quot;{searchTerm}&quot;
              </div>
            )}
          </div>

          {/* Status bar */}
          <div className="bfm-flow-status">
            <span className="bfm-stat">
              Nodes: <span className="bfm-stat-value">{flowData.stats.totalNodes}</span>
            </span>
            <span className="bfm-stat">
              Depth: <span className="bfm-stat-value">{flowData.stats.maxDepth}</span>
            </span>
            <span className="bfm-stat">
              Duration:{' '}
              <span className="bfm-stat-value">
                {flowData.stats.totalDurMs >= 1000
                  ? `${(flowData.stats.totalDurMs / 1000).toFixed(1)}s`
                  : `${flowData.stats.totalDurMs}ms`}
              </span>
            </span>
            {flowData.stats.orphaned > 0 && (
              <span className="bfm-stat">
                Orphaned: <span className="bfm-stat-value">{flowData.stats.orphaned}</span>
              </span>
            )}
            {flowData.stats.hasError && (
              <span className="bfm-stat bfm-stat--error">
                <Tag color="error" style={{ fontSize: 10, lineHeight: '14px', padding: '0 3px' }}>
                  HAS ERROR
                </Tag>
              </span>
            )}
            <span className="bfm-stat" style={{ marginLeft: 'auto', fontSize: 11 }}>
              {flowData.actionTypes?.join(', ')}
            </span>
          </div>
        </div>
      </SelectedNodeContext.Provider>
    </RootDurationContext.Provider>
  );
}

// ── Main FlowView ─────────────────────────────────────────

export default function FlowView() {
  const {
    trackGroups, selectedTrack, flowData, flowLoading,
    selectTrack, fetchFlow,
  } = useStore();

  // Fix 3: Error state for flow fetching
  const [flowError, setFlowError] = useState(false);

  // Fetch flow when selectedTrack changes
  useEffect(() => {
    if (selectedTrack) {
      setFlowError(false);
      fetchFlow(selectedTrack).catch(() => {
        setFlowError(true);
      });
    }
  }, [selectedTrack, fetchFlow]);

  const retry = useCallback(() => {
    if (selectedTrack) {
      setFlowError(false);
      fetchFlow(selectedTrack).catch(() => {
        setFlowError(true);
      });
    }
  }, [selectedTrack, fetchFlow]);

  const handleSelectTrack = useCallback((trackId: string) => {
    selectTrack(trackId);
  }, [selectTrack]);

  // Render content based on state
  const renderCanvas = () => {
    if (!selectedTrack) {
      return (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%' }}>
          <Empty
            image={<ApartmentOutlined style={{ fontSize: 48, color: '#bfbfbf' }} />}
            description="Select a track group to visualize its execution flow"
          />
        </div>
      );
    }

    if (flowLoading) {
      return (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%' }}>
          <Spin tip="Building flow tree..." size="large" />
        </div>
      );
    }

    // Fix 3: Error state with retry
    if (flowError) {
      return (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%' }}>
          <Result
            status="error"
            title="Failed to build flow tree"
            extra={<Button onClick={retry}>Retry</Button>}
          />
        </div>
      );
    }

    if (!flowData) {
      return (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%' }}>
          <Empty description="No tracked entries in this group" />
        </div>
      );
    }

    return (
      <ReactFlowProvider>
        <FlowCanvas flowData={flowData} />
      </ReactFlowProvider>
    );
  };

  return (
    <div className="bfm-flow-split" style={{ height: 'calc(100vh - 240px)' }}>
      {/* Left sidebar: track group list */}
      <div className="bfm-flow-split-left">
        {trackGroups.map((group) => (
          <div
            key={group.trackId}
            className={`bfm-track-list-item ${selectedTrack === group.trackId ? 'bfm-track-list-item--active' : ''}`}
            onClick={() => handleSelectTrack(group.trackId)}
          >
            <div className="bfm-track-id">{group.trackId}</div>
            <div className="bfm-track-meta">
              {group.durationMs >= 1000
                ? `${(group.durationMs / 1000).toFixed(1)}s`
                : `${group.durationMs}ms`}
              {' · '}
              {group.entryCount} entries
              {group.hasError && <Tag color="error" style={{ marginLeft: 4, fontSize: 10, lineHeight: '14px', padding: '0 3px' }}>ERR</Tag>}
            </div>
          </div>
        ))}
      </div>

      {/* Right main: toolbar + canvas + status */}
      <div className="bfm-flow-split-right">
        {renderCanvas()}
      </div>
    </div>
  );
}
