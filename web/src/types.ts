export interface LogEntry {
  id: number;
  level: string;
  timestamp: string;
  className: string;
  message: string;
  rawLine: string;
  lineNumber: number;
  isTracked: boolean;
  trackId?: string;
  trackGroup?: string;
  actionType?: string;
  actionName?: string;
  stage?: string;
  businessData?: string;
  hasPerfData: boolean;
  costTime: number;
  totalMemory: number;
  freeMemory: number;
}

export interface ParseResult {
  totalLines: number;
  debugCount: number;
  infoCount: number;
  warnCount: number;
  errorCount: number;
  trackCount: number;
  methodCount: number;
  timeStart?: string;
  timeEnd?: string;
}

export interface PaginatedResult {
  items: LogEntry[];
  total: number;
  page: number;
  pageSize: number;
}

export interface TrackGroupInfo {
  trackId: string;
  entryCount: number;
  startTime: string;
  endTime: string;
  durationMs: number;
  hasError: boolean;
  hasWarn: boolean;
  methods: string[];
}

export interface MethodInfo {
  name: string;
  callCount: number;
  minCostMs: number;
  maxCostMs: number;
  avgCostMs: number;
  hasError: boolean;
}

// Flow DAG types
export interface FlowNode {
  id: string;
  actionType: string;
  actionName: string;
  startTime: string;
  endTime?: string;
  costTimeMs: number;
  totalMem?: number;
  freeMem?: number;
  businessData?: string;
  hasError: boolean;
  orphaned: boolean;
  debugCount: number;
  children: FlowNode[];
  beginEntryId: number;
  endEntryId?: number;
}

export interface FlowStats {
  totalNodes: number;
  maxDepth: number;
  orphaned: number;
  hasError: boolean;
  totalDurMs: number;
}

export interface FlowResult {
  root: FlowNode;
  stats: FlowStats;
  actionTypes: string[];
}
