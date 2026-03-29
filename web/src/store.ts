import { create } from 'zustand';
import axios from 'axios';
import type { LogEntry, TrackGroupInfo, MethodInfo, PaginatedResult, FlowResult, ParseResult } from './types';

export type ViewTab = 'timeline' | 'tracks' | 'methods' | 'errors' | 'flow';

interface AppState {
  loading: boolean;
  stats: ParseResult | null;
  currentTab: ViewTab;
  theme: 'light' | 'dark';

  // Timeline
  logs: LogEntry[];
  logsTotal: number;
  logsPage: number;
  logsLevel: string;
  logsSearch: string;

  // Tracks
  trackGroups: TrackGroupInfo[];
  selectedTrack: string | null;
  trackEntries: LogEntry[];
  trackEntriesTotal: number;
  trackEntriesPage: number;

  // Methods
  methods: MethodInfo[];
  selectedMethod: string | null;
  methodEntries: LogEntry[];
  methodEntriesTotal: number;
  methodEntriesPage: number;

  // Errors
  errors: LogEntry[];
  errorsTotal: number;
  errorsPage: number;

  // Flow
  flowData: FlowResult | null;
  flowLoading: boolean;

  // Detail
  selectedEntry: LogEntry | null;
  detailOpen: boolean;

  // Actions
  uploadFile: (file: File) => Promise<void>;
  setTab: (tab: ViewTab) => void;
  toggleTheme: () => void;
  fetchLogs: (page?: number) => Promise<void>;
  setLogsFilter: (level: string, search: string) => void;
  fetchTrackGroups: () => Promise<void>;
  selectTrack: (trackId: string) => Promise<void>;
  fetchMethods: () => Promise<void>;
  selectMethod: (name: string) => Promise<void>;
  fetchErrors: (page?: number) => Promise<void>;
  fetchFlow: (trackGroupId: string) => Promise<void>;
  showDetail: (entry: LogEntry) => void;
  closeDetail: () => void;
}

export const useStore = create<AppState>((set, get) => ({
  loading: false,
  stats: null,
  currentTab: 'timeline',
  theme: (localStorage.getItem('bfm-theme') as 'light' | 'dark') || 'dark',

  logs: [],
  logsTotal: 0,
  logsPage: 1,
  logsLevel: '',
  logsSearch: '',

  trackGroups: [],
  selectedTrack: null,
  trackEntries: [],
  trackEntriesTotal: 0,
  trackEntriesPage: 1,

  methods: [],
  selectedMethod: null,
  methodEntries: [],
  methodEntriesTotal: 0,
  methodEntriesPage: 1,

  errors: [],
  errorsTotal: 0,
  errorsPage: 1,

  flowData: null,
  flowLoading: false,

  selectedEntry: null,
  detailOpen: false,

  uploadFile: async (file: File) => {
    set({ loading: true });
    try {
      const formData = new FormData();
      formData.append('file', file);
      const res = await axios.post('/api/upload', formData);
      set({
        stats: res.data.stats,
        loading: false,
        // Reset all tab data for new file
        logs: [], logsTotal: 0,
        trackGroups: [], selectedTrack: null, trackEntries: [], trackEntriesTotal: 0,
        methods: [], selectedMethod: null, methodEntries: [], methodEntriesTotal: 0,
        errors: [], errorsTotal: 0,
        flowData: null, flowLoading: false,
        selectedEntry: null, detailOpen: false,
      });
      // Auto-load first tab data
      get().fetchLogs(1);
    } catch {
      set({ loading: false });
    }
  },

  setTab: (tab) => {
    set({ currentTab: tab });
    const s = get();
    if (tab === 'timeline' && s.logs.length === 0) s.fetchLogs(1);
    if (tab === 'tracks' && s.trackGroups.length === 0) s.fetchTrackGroups();
    if (tab === 'methods' && s.methods.length === 0) s.fetchMethods();
    if (tab === 'errors' && s.errors.length === 0) s.fetchErrors(1);
    // flow tab auto-selects first track if none selected
    if (tab === 'flow' && !s.selectedTrack && s.trackGroups.length === 0) s.fetchTrackGroups();
  },

  toggleTheme: () => {
    const next = get().theme === 'dark' ? 'light' : 'dark';
    set({ theme: next });
    localStorage.setItem('bfm-theme', next);
  },

  fetchLogs: async (page?: number) => {
    const s = get();
    const p = page || s.logsPage;
    const res = await axios.get<PaginatedResult>('/api/logs', {
      params: { page: p, pageSize: 100, level: s.logsLevel || undefined, search: s.logsSearch || undefined },
    });
    set({ logs: res.data.items, logsTotal: res.data.total, logsPage: p });
  },

  setLogsFilter: (level, search) => {
    set({ logsLevel: level, logsSearch: search, logsPage: 1 });
    get().fetchLogs(1);
  },

  fetchTrackGroups: async () => {
    const res = await axios.get<TrackGroupInfo[]>('/api/tracks');
    set({ trackGroups: res.data });
  },

  selectTrack: async (trackId: string) => {
    set({ selectedTrack: trackId, trackEntriesPage: 1 });
    const res = await axios.get<PaginatedResult>(`/api/tracks/${encodeURIComponent(trackId)}`, {
      params: { page: 1, pageSize: 200 },
    });
    set({ trackEntries: res.data.items, trackEntriesTotal: res.data.total });
  },

  fetchMethods: async () => {
    const res = await axios.get<MethodInfo[]>('/api/methods');
    set({ methods: res.data });
  },

  selectMethod: async (name: string) => {
    set({ selectedMethod: name, methodEntriesPage: 1 });
    const res = await axios.get<PaginatedResult>(`/api/methods/${encodeURIComponent(name)}`, {
      params: { page: 1, pageSize: 100 },
    });
    set({ methodEntries: res.data.items, methodEntriesTotal: res.data.total });
  },

  fetchErrors: async (page?: number) => {
    const p = page || get().errorsPage;
    const res = await axios.get<PaginatedResult>('/api/errors', {
      params: { page: p, pageSize: 100 },
    });
    set({ errors: res.data.items, errorsTotal: res.data.total, errorsPage: p });
  },

  fetchFlow: async (trackGroupId: string) => {
    set({ flowLoading: true, flowData: null });
    try {
      const res = await axios.get<FlowResult>(`/api/tracks/${encodeURIComponent(trackGroupId)}/flow`);
      set({ flowData: res.data, flowLoading: false });
    } catch (err) {
      set({ flowLoading: false });
      throw err;
    }
  },

  showDetail: (entry) => set({ selectedEntry: entry, detailOpen: true }),
  closeDetail: () => set({ detailOpen: false, selectedEntry: null }),
}));
