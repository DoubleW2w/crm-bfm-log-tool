package store

import (
	"fmt"
	"log"
	"sort"
	"time"

	"crm-bfm-log-tool/internal/parser"
)

// FlowNode represents a node in the execution flow DAG.
type FlowNode struct {
	ID           string     `json:"id"`
	ActionType   string     `json:"actionType"`
	ActionName   string     `json:"actionName"`
	StartTime    time.Time  `json:"startTime"`
	EndTime      *time.Time `json:"endTime,omitempty"`
	CostTimeMs   int64      `json:"costTimeMs"`
	TotalMem     int64      `json:"totalMem,omitempty"`
	FreeMem      int64      `json:"freeMem,omitempty"`
	BusinessData string    `json:"businessData,omitempty"`
	HasError     bool       `json:"hasError"`
	Orphaned     bool       `json:"orphaned"`
	DebugCount   int        `json:"debugCount"` // collapsed debug entries
	Children     []FlowNode `json:"children"`

	// Link back to original entries
	BeginEntryID int64 `json:"beginEntryId"`
	EndEntryID   int64 `json:"endEntryId,omitempty"`

	// Interval for nesting algorithm
	startNS int64 // nanosecond timestamp for comparison
	endNS   int64
}

// FlowResult holds the result of flow tree building.
type FlowResult struct {
	Root          FlowNode   `json:"root"`
	Stats         FlowStats  `json:"stats"`
	ActionTypes   []string   `json:"actionTypes"`
}

// FlowStats holds statistics about the flow tree.
type FlowStats struct {
	TotalNodes   int   `json:"totalNodes"`
	MaxDepth     int   `json:"maxDepth"`
	Orphaned     int   `json:"orphaned"`
	HasError     bool  `json:"hasError"`
	TotalDurMs   int64 `json:"totalDurMs"`
}

// pairedEntry holds a begin/end pair for tree building.
type pairedEntry struct {
	actionType string
	actionName string
	beginEntry *parser.LogEntry
	endEntry   *parser.LogEntry // nil if orphaned
	debugEntries []*parser.LogEntry
	startTime  time.Time
	endTime    time.Time // zero if orphaned
	costTimeMs int64
	hasError   bool
	orphaned   bool
}

// GetFlow builds and returns the flow tree for a track group.
// Results are cached after first build, invalidated on Load().
func (s *LogStore) GetFlow(groupID string) *FlowResult {
	s.mu.RLock()
	cached, ok := s.flowCache[groupID]
	s.mu.RUnlock()
	if ok {
		return cached
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock
	if cached, ok := s.flowCache[groupID]; ok {
		return cached
	}

	indices := s.trackIndex[groupID]
	if indices == nil {
		return nil
	}

	result := s.buildFlowTree(groupID, indices)
	if result != nil {
		if s.flowCache == nil {
			s.flowCache = make(map[string]*FlowResult)
		}
		s.flowCache[groupID] = result
	}
	return result
}

// invalidateFlowCache clears the flow cache. Called from Load().
func (s *LogStore) invalidateFlowCache() {
	s.flowCache = nil
}

// buildFlowTree constructs the execution flow tree from tracked entries.
func (s *LogStore) buildFlowTree(groupID string, indices []int) *FlowResult {
	// Collect tracked entries
	var entries []parser.LogEntry
	for _, idx := range indices {
		e := s.entries[idx]
		if e.IsTracked && e.Stage != "" {
			entries = append(entries, e)
		}
	}
	if len(entries) == 0 {
		return nil
	}

	// Sort by timestamp
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Timestamp.Before(entries[j].Timestamp)
	})

	// Group by (ActionType + ActionName) for pairing
	type groupKey struct {
		actionType string
		actionName string
	}
	groups := make(map[groupKey][]*parser.LogEntry)
	for i := range entries {
		e := &entries[i]
		key := groupKey{e.ActionType, e.ActionName}
		groups[key] = append(groups[key], e)
	}

	// Pair begin/end within each group
	var paired []*pairedEntry
	for key, group := range groups {
		paired = append(paired, pairEntries(key.actionType, key.actionName, group)...)
	}

	// Sort paired entries by start time
	sort.Slice(paired, func(i, j int) bool {
		return paired[i].startTime.Before(paired[j].startTime)
	})

	// Collect unique action types
	actionTypeSet := make(map[string]bool)
	for _, e := range entries {
		actionTypeSet[e.ActionType] = true
	}
	var actionTypes []string
	for at := range actionTypeSet {
		actionTypes = append(actionTypes, at)
	}
	sort.Strings(actionTypes)

	// Handle single-entry action types (leaf nodes)
	// Add unpaired single entries (NEXT, EVENT, etc. that don't have begin/end pairs)
	// Build a set of already-paired entry pointers for O(1) lookup
	pairedEntrySet := make(map[*parser.LogEntry]bool)
	for _, p := range paired {
		if p.beginEntry != nil {
			pairedEntrySet[p.beginEntry] = true
		}
		if p.endEntry != nil {
			pairedEntrySet[p.endEntry] = true
		}
	}
	for i := range entries {
		e := &entries[i]
		if e.Stage == "debug" || e.Stage == "begin" || e.Stage == "end" ||
			e.Stage == "call_begin" || e.Stage == "call_end" ||
			e.Stage == "call_error" || e.Stage == "error" {
			continue
		}
		if pairedEntrySet[e] {
			continue
		}
		if e.CostTime >= 0 {
			paired = append(paired, &pairedEntry{
				actionType: e.ActionType,
				actionName: e.ActionName,
				beginEntry: e,
				startTime:  e.Timestamp,
				endTime:    e.Timestamp,
				costTimeMs: e.CostTime,
			})
		}
	}
	sort.Slice(paired, func(i, j int) bool {
		return paired[i].startTime.Before(paired[j].startTime)
	})

	// Build tree using interval nesting with stack
	root := FlowNode{
		ID:           "root",
		ActionType:   "ROOT",
		ActionName:   groupID,
		StartTime:    entries[0].Timestamp,
		CostTimeMs:   0,
		BeginEntryID: entries[0].ID,
		startNS:      entries[0].Timestamp.UnixNano(),
	}
	if last := entries[len(entries)-1]; last.Timestamp.After(root.StartTime) {
		t := last.Timestamp
		root.EndTime = &t
		root.endNS = t.UnixNano()
		root.CostTimeMs = t.Sub(root.StartTime).Milliseconds()
	} else {
		root.endNS = root.startNS
	}

	// Convert paired entries to FlowNodes
	nodes := make([]FlowNode, 0, len(paired))
	for i, p := range paired {
		node := FlowNode{
			ID:           fmt.Sprintf("node-%d", i),
			ActionType:   p.actionType,
			ActionName:   p.actionName,
			StartTime:    p.startTime,
			CostTimeMs:   p.costTimeMs,
			HasError:     p.hasError,
			Orphaned:     p.orphaned,
			DebugCount:   len(p.debugEntries),
			BeginEntryID: p.beginEntry.ID,
			startNS:      p.startTime.UnixNano(),
		}
		if p.beginEntry != nil {
			node.BusinessData = p.beginEntry.BusinessData
			node.TotalMem = p.beginEntry.TotalMemory
			node.FreeMem = p.beginEntry.FreeMemory
		}
		if !p.endTime.IsZero() {
			node.EndTime = &p.endTime
			node.endNS = p.endTime.UnixNano()
		} else {
			node.endNS = node.startNS
		}
		if p.endEntry != nil {
			node.EndEntryID = p.endEntry.ID
		}
		nodes = append(nodes, node)
	}

	// Interval nesting: build parent-child relationships
	// Stack-based algorithm: maintain stack of open nodes
	type stackItem struct {
		index int
		node  *FlowNode
	}
	var stack []stackItem
	rootNodes := &root.Children

	for i := range nodes {
		node := &nodes[i]
		nodeStart := node.startNS
		nodeEnd := node.endNS
		if nodeEnd < nodeStart {
			nodeEnd = nodeStart // inverted interval fix
		}

		// Pop stack until finding a parent that contains this node
		for len(stack) > 0 {
			top := stack[len(stack)-1]
			parentEnd := top.node.endNS
			if parentEnd < top.node.startNS {
				parentEnd = top.node.startNS
			}
			if nodeEnd > parentEnd {
				// This node extends beyond parent, pop
				stack = stack[:len(stack)-1]
				continue
			}
			break
		}

		if len(stack) == 0 {
			// No parent, add to root
			*rootNodes = append(*rootNodes, *node)
			// Update reference to the actual node in the slice
			actual := &(*rootNodes)[len(*rootNodes)-1]
			stack = append(stack, stackItem{index: i, node: actual})
		} else {
			// Add as child of top of stack
			parent := stack[len(stack)-1].node
			parent.Children = append(parent.Children, *node)
			actual := &parent.Children[len(parent.Children)-1]
			stack = append(stack, stackItem{index: i, node: actual})
		}
	}

	// Compute stats
	stats := FlowStats{}
	stats.TotalDurMs = root.CostTimeMs
	stats.HasError = false
	countNodes(&root, &stats, 0)

	return &FlowResult{
		Root:        root,
		Stats:       stats,
		ActionTypes: actionTypes,
	}
}

// pairEntries pairs begin/end entries within an action group.
func pairEntries(actionType, actionName string, entries []*parser.LogEntry) []*pairedEntry {
	var begins []*parser.LogEntry
	var ends []*parser.LogEntry
	var callBegins []*parser.LogEntry
	var callEnds []*parser.LogEntry
	var debugs []*parser.LogEntry
	var errors []*parser.LogEntry

	for _, e := range entries {
		switch e.Stage {
		case "begin":
			begins = append(begins, e)
		case "end":
			ends = append(ends, e)
		case "error":
			errors = append(errors, e)
		case "call_begin":
			callBegins = append(callBegins, e)
		case "call_end":
			callEnds = append(callEnds, e)
		case "call_error":
			callEnds = append(callEnds, e) // treat as call_end with error
		case "debug":
			debugs = append(debugs, e)
		}
	}

	var results []*pairedEntry

	// Pair begins with ends by timestamp order
	paired := 0
	for _, b := range begins {
		p := &pairedEntry{
			actionType: actionType,
			actionName: actionName,
			beginEntry: b,
			startTime:  b.Timestamp,
			costTimeMs: 0,
		}

		// Find matching end (first end that is >= begin timestamp)
		matched := false
		for i := paired; i < len(ends); i++ {
			e := ends[i]
			if e.Timestamp.Before(b.Timestamp) {
				// Inverted interval: end is before begin
				log.Printf("WARN: inverted interval for %s/%s in %s",
					actionType, actionName, b.TrackGroup)
				p.orphaned = true
				break
			}
			// Match: first end at or after begin
			p.endEntry = e
			p.endTime = e.Timestamp
			p.costTimeMs = e.Timestamp.Sub(b.Timestamp).Milliseconds()
			if e.CostTime > 0 {
				p.costTimeMs = e.CostTime
			}
			if e.Level == "ERROR" || b.Level == "ERROR" {
				p.hasError = true
			}
			matched = true
			paired = i + 1
			break
		}

		if !matched && !p.orphaned {
			p.orphaned = true
			p.costTimeMs = 0
			if b.Level == "ERROR" {
				p.hasError = true
			}
		}

		p.debugEntries = debugs
		results = append(results, p)
	}

	// Pair call_begin with call_end (consume matched entries to prevent reuse)
	callPaired := 0
	for _, cb := range callBegins {
		p := &pairedEntry{
			actionType: actionType,
			actionName: actionName,
			beginEntry: cb,
			startTime:  cb.Timestamp,
			costTimeMs: 0,
		}
		matched := false
		for i := callPaired; i < len(callEnds); i++ {
			ce := callEnds[i]
			if ce.Timestamp.Before(cb.Timestamp) {
				continue // skip call_end before this call_begin
			}
			p.endEntry = ce
			p.endTime = ce.Timestamp
			p.costTimeMs = ce.Timestamp.Sub(cb.Timestamp).Milliseconds()
			if ce.CostTime > 0 {
				p.costTimeMs = ce.CostTime
			}
			if ce.Level == "ERROR" {
				p.hasError = true
			}
			matched = true
			callPaired = i + 1
			break
		}
		if !matched {
			p.orphaned = true
		}
		results = append(results, p)
	}

	// Unmatched ends are discarded per spec

	// Standalone errors
	for _, e := range errors {
		p := &pairedEntry{
			actionType: actionType,
			actionName: actionName,
			beginEntry: e,
			startTime:  e.Timestamp,
			endTime:    e.Timestamp,
			costTimeMs: 0,
			hasError:   true,
		}
		results = append(results, p)
	}

	// If no begin/end pairs and no calls, create leaf from debug entries
	if len(results) == 0 && len(debugs) > 0 {
		p := &pairedEntry{
			actionType:   actionType,
			actionName:   actionName,
			beginEntry:   debugs[0],
			startTime:    debugs[0].Timestamp,
			endTime:      debugs[0].Timestamp,
			costTimeMs:   0,
			debugEntries: debugs,
		}
		results = append(results, p)
	}

	return results
}

// countNodes recursively counts nodes and computes stats.
func countNodes(node *FlowNode, stats *FlowStats, depth int) {
	stats.TotalNodes++
	if depth > stats.MaxDepth {
		stats.MaxDepth = depth
	}
	if node.HasError {
		stats.HasError = true
	}
	if node.Orphaned {
		stats.Orphaned++
	}
	for i := range node.Children {
		countNodes(&node.Children[i], stats, depth+1)
	}
}
