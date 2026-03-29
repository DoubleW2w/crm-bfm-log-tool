package store

import (
	"sort"
	"sync"
	"time"

	"crm-bfm-log-tool/internal/parser"
)

// TrackGroupInfo holds aggregated info for a track group.
type TrackGroupInfo struct {
	TrackID    string    `json:"trackId"`
	EntryCount int       `json:"entryCount"`
	StartTime  time.Time `json:"startTime"`
	EndTime    time.Time `json:"endTime"`
	DurationMs int64     `json:"durationMs"`
	HasError   bool      `json:"hasError"`
	HasWarn    bool      `json:"hasWarn"`
	Methods    []string  `json:"methods"`
}

// MethodInfo holds aggregated info for a method.
type MethodInfo struct {
	Name      string `json:"name"`
	CallCount int    `json:"callCount"`
	MinCostMs int64  `json:"minCostMs"`
	MaxCostMs int64  `json:"maxCostMs"`
	AvgCostMs int64  `json:"avgCostMs"`
	HasError  bool   `json:"hasError"`
}

// LogStore holds parsed entries with indices for fast querying.
type LogStore struct {
	mu sync.RWMutex

	entries []parser.LogEntry
	stats   parser.ParseResult

	// Indices
	trackGroups  map[string]*TrackGroupInfo // groupID → info
	trackIndex   map[string][]int           // groupID → entry indices
	methodIndex  map[string][]int           // methodName → entry indices
	methodInfos  map[string]*MethodInfo     // methodName → info
	errorIndices []int                       // indices of error/warn entries

	// Flow tree cache (invalidated on Load)
	flowCache map[string]*FlowResult // groupID → flow tree
}

// New creates an empty LogStore.
func New() *LogStore {
	return &LogStore{
		trackGroups: make(map[string]*TrackGroupInfo),
		trackIndex:  make(map[string][]int),
		methodIndex: make(map[string][]int),
		methodInfos: make(map[string]*MethodInfo),
	}
}

// Load parses entries and builds all indices.
func (s *LogStore) Load(entries []parser.LogEntry, stats *parser.ParseResult) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries = entries
	s.stats = *stats
	s.errorIndices = nil

	// Invalidate flow cache
	s.invalidateFlowCache()

	// Reset indices
	s.trackGroups = make(map[string]*TrackGroupInfo)
	s.trackIndex = make(map[string][]int)
	s.methodIndex = make(map[string][]int)
	s.methodInfos = make(map[string]*MethodInfo)

	s.buildIndices()
}

// Clear removes all data.
func (s *LogStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries = nil
	s.stats = parser.ParseResult{}
	s.trackGroups = make(map[string]*TrackGroupInfo)
	s.trackIndex = make(map[string][]int)
	s.methodIndex = make(map[string][]int)
	s.methodInfos = make(map[string]*MethodInfo)
	s.errorIndices = nil
	s.invalidateFlowCache()
}

func (s *LogStore) buildIndices() {
	for i, entry := range s.entries {
		if entry.IsTracked {
			group := entry.TrackGroup
			s.trackIndex[group] = append(s.trackIndex[group], i)

			info, exists := s.trackGroups[group]
			if !exists {
				info = &TrackGroupInfo{
					TrackID:   group,
					StartTime: entry.Timestamp,
					EndTime:   entry.Timestamp,
					Methods:   []string{},
				}
				s.trackGroups[group] = info
			}
			info.EntryCount++
			if entry.Timestamp.Before(info.StartTime) {
				info.StartTime = entry.Timestamp
			}
			if entry.Timestamp.After(info.EndTime) {
				info.EndTime = entry.Timestamp
			}
			if entry.Level == "ERROR" {
				info.HasError = true
			}
			if entry.Level == "WARN" {
				info.HasWarn = true
			}
			if entry.ActionType == "BO_METHOD" && entry.ActionName != "" {
				// Deduplicate method names in the group
				found := false
				for _, m := range info.Methods {
					if m == entry.ActionName {
						found = true
						break
					}
				}
				if !found {
					info.Methods = append(info.Methods, entry.ActionName)
				}
			}
		}

		// Method index (only BO_METHOD with action name)
		if entry.ActionType == "BO_METHOD" && entry.ActionName != "" {
			s.methodIndex[entry.ActionName] = append(s.methodIndex[entry.ActionName], i)

			mi, exists := s.methodInfos[entry.ActionName]
			if !exists {
				mi = &MethodInfo{
					Name:      entry.ActionName,
					MinCostMs: entry.CostTime,
					MaxCostMs: entry.CostTime,
				}
				s.methodInfos[entry.ActionName] = mi
			}
			mi.CallCount++
			if entry.CostTime > 0 {
				if mi.MinCostMs == 0 || entry.CostTime < mi.MinCostMs {
					mi.MinCostMs = entry.CostTime
				}
				if entry.CostTime > mi.MaxCostMs {
					mi.MaxCostMs = entry.CostTime
				}
			}
			if entry.Level == "ERROR" {
				mi.HasError = true
			}
		}

		// Error/warn index
		if entry.Level == "ERROR" || entry.Level == "WARN" {
			s.errorIndices = append(s.errorIndices, i)
		}
	}

	// Compute avg cost and duration for track groups
	for _, mi := range s.methodInfos {
		if mi.CallCount > 0 {
			var totalCost int64
			for _, idx := range s.methodIndex[mi.Name] {
				totalCost += s.entries[idx].CostTime
			}
			mi.AvgCostMs = totalCost / int64(mi.CallCount)
		}
	}

	for _, info := range s.trackGroups {
		info.DurationMs = info.EndTime.Sub(info.StartTime).Milliseconds()
	}

	// Update stats
	s.stats.TrackCount = len(s.trackGroups)
	s.stats.MethodCount = len(s.methodInfos)
}

// GetStats returns overall statistics.
func (s *LogStore) GetStats() parser.ParseResult {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stats
}

// GetLogs returns paginated log entries with optional level filter and text search.
func (s *LogStore) GetLogs(page, pageSize int, level, search string) *parser.PaginatedResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Collect matching indices
	var indices []int
	for i, entry := range s.entries {
		if level != "" && entry.Level != level {
			continue
		}
		if search != "" {
			// Simple case-insensitive contains search
			if !containsIgnoreCase(entry.Message, search) &&
				!containsIgnoreCase(entry.ClassName, search) &&
				!containsIgnoreCase(entry.RawLine, search) {
				continue
			}
		}
		indices = append(indices, i)
	}

	return s.paginate(indices, page, pageSize)
}

// GetTrackGroups returns all track groups sorted by start time.
func (s *LogStore) GetTrackGroups() []TrackGroupInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	groups := make([]TrackGroupInfo, 0, len(s.trackGroups))
	for _, info := range s.trackGroups {
		groups = append(groups, *info)
	}
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].StartTime.Before(groups[j].StartTime)
	})
	return groups
}

// GetTrackEntries returns paginated entries for a track group.
func (s *LogStore) GetTrackEntries(groupID string, page, pageSize int) *parser.PaginatedResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	indices := s.trackIndex[groupID]
	if indices == nil {
		return &parser.PaginatedResult{Items: []parser.LogEntry{}, Total: 0, Page: page, PageSize: pageSize}
	}
	return s.paginate(indices, page, pageSize)
}

// GetMethods returns all methods sorted by call count.
func (s *LogStore) GetMethods() []MethodInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	methods := make([]MethodInfo, 0, len(s.methodInfos))
	for _, mi := range s.methodInfos {
		methods = append(methods, *mi)
	}
	sort.Slice(methods, func(i, j int) bool {
		return methods[i].CallCount > methods[j].CallCount
	})
	return methods
}

// GetMethodEntries returns paginated entries for a method.
func (s *LogStore) GetMethodEntries(methodName string, page, pageSize int) *parser.PaginatedResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	indices := s.methodIndex[methodName]
	if indices == nil {
		return &parser.PaginatedResult{Items: []parser.LogEntry{}, Total: 0, Page: page, PageSize: pageSize}
	}
	return s.paginate(indices, page, pageSize)
}

// GetErrors returns paginated error/warn entries.
func (s *LogStore) GetErrors(page, pageSize int) *parser.PaginatedResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.paginate(s.errorIndices, page, pageSize)
}

// paginate creates a paginated result from entry indices.
func (s *LogStore) paginate(indices []int, page, pageSize int) *parser.PaginatedResult {
	total := int64(len(indices))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}

	start := (page - 1) * pageSize
	if start >= len(indices) {
		return &parser.PaginatedResult{
			Items:    []parser.LogEntry{},
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		}
	}

	end := start + pageSize
	if end > len(indices) {
		end = len(indices)
	}

	items := make([]parser.LogEntry, 0, end-start)
	for _, idx := range indices[start:end] {
		items = append(items, s.entries[idx])
	}

	return &parser.PaginatedResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
}

func containsIgnoreCase(s, substr string) bool {
	sLen := len(s)
	subLen := len(substr)
	if subLen == 0 || subLen > sLen {
		return false
	}
	// Simple byte-level case-insensitive search
	sLower := toLower(s)
	subLower := toLower(substr)
	for i := 0; i <= len(sLower)-len(subLower); i++ {
		if sLower[i:i+len(subLower)] == subLower {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		result[i] = c
	}
	return string(result)
}
