package parser

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const maxLineLength = 10 * 1024 * 1024 // 10MB max line length

var (
	// Standard log line: LEVEL TIMESTAMP CLASSNAME- MESSAGE
	standardLogRe = regexp.MustCompile(
		`^(DEBUG|INFO|WARN|ERROR)\s+(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+)\s+(\S+?)-\s*(.*)$`)

	// Time parser layout
	timeLayout = "2006-01-02 15:04:05.000"
)

// Parse reads a log file and returns structured entries and statistics.
func Parse(reader io.Reader) ([]LogEntry, *ParseResult, error) {
	scanner := bufio.NewScanner(reader)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, maxLineLength)

	var entries []LogEntry
	result := &ParseResult{}
	var idCounter int64

	for scanner.Scan() {
		line := scanner.Text()
		lineNum := result.TotalLines + 1
		result.TotalLines++

		entry, ok := parseLine(line, lineNum)
		if !ok {
			continue
		}

		idCounter++
		entry.ID = idCounter

		switch entry.Level {
		case "ERROR":
			result.ErrorCount++
		case "WARN":
			result.WarnCount++
		case "DEBUG":
			result.DebugCount++
		case "INFO":
			result.InfoCount++
		}

		if result.TimeStart == nil || entry.Timestamp.Before(*result.TimeStart) {
			ts := entry.Timestamp
			result.TimeStart = &ts
		}
		if result.TimeEnd == nil || entry.Timestamp.After(*result.TimeEnd) {
			ts := entry.Timestamp
			result.TimeEnd = &ts
		}

		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return entries, result, fmt.Errorf("scanner error: %w", err)
	}

	return entries, result, nil
}

// parseLine parses a single log line into a LogEntry.
func parseLine(line string, lineNum int) (LogEntry, bool) {
	matches := standardLogRe.FindStringSubmatch(line)
	if matches == nil {
		return LogEntry{}, false
	}

	level := matches[1]
	tsStr := matches[2]
	className := matches[3]
	message := matches[4]

	ts, err := time.Parse(timeLayout, tsStr)
	if err != nil {
		return LogEntry{}, false
	}

	entry := LogEntry{
		Level:      level,
		Timestamp:  ts,
		ClassName:  className,
		Message:    message,
		RawLine:    line,
		LineNumber: lineNum,
	}

	// Check if this is a TrackLogger line (contains #=# delimiter)
	if strings.Contains(message, "#=#") {
		parseTrackFields(&entry, message)
	}

	return entry, true
}

// parseTrackFields extracts TrackLogger structured fields from message.
// Format: #=#TRACK_ID#=#ACTION_TYPE#=#STAGE{perf}#=#DATA
func parseTrackFields(entry *LogEntry, message string) {
	entry.IsTracked = true

	parts := strings.SplitN(message, "#=#", 6)
	if len(parts) < 4 {
		return
	}

	// parts[0] is text before first #=# (could be empty or prefix text)
	// parts[1] = TRACK_ID (e.g. "custOrder-472672:174443-2" or "174448-1")
	// parts[2] = ACTION_TYPE (e.g. "BO_METHOD:SubmitOrder", "NEXT:", "INVOKE_FILTER:SADivideService")
	// parts[3] = STAGE (e.g. "begin{...}" or "end{...}" or "call_begin{...}")
	// parts[4] = DATA (business context, can be very large)

	if len(parts) >= 2 {
		entry.TrackID = parts[1]
		entry.TrackGroup = extractTrackGroup(parts[1])
	}

	if len(parts) >= 3 {
		classifyAction(entry, parts[2])
	}

	if len(parts) >= 4 {
		parseStage(entry, parts[3])
	}

	if len(parts) >= 5 {
		entry.BusinessData = parts[4]
	}
}

// extractTrackGroup extracts the business group from a track ID.
// "custOrder-472672:174443-2" → "custOrder-472672"
// "174448-1" → "174448"
func extractTrackGroup(trackID string) string {
	if idx := strings.Index(trackID, ":"); idx > 0 {
		return trackID[:idx]
	}
	if idx := strings.Index(trackID, "-"); idx > 0 {
		return trackID[:idx]
	}
	return trackID
}

// classifyAction parses action type and name.
func classifyAction(entry *LogEntry, action string) {
	if idx := strings.Index(action, ":"); idx >= 0 {
		entry.ActionType = action[:idx]
		entry.ActionName = action[idx+1:]
	} else {
		entry.ActionType = action
	}

	// Normalize known action types
	switch {
	case strings.HasPrefix(entry.ActionType, "BO_METHOD"):
		entry.ActionType = "BO_METHOD"
	case strings.HasPrefix(entry.ActionType, "NEXT"):
		entry.ActionType = "NEXT"
	case strings.HasPrefix(entry.ActionType, "EVENT"):
		entry.ActionType = "EVENT"
	case strings.HasPrefix(entry.ActionType, "INVOKE_FILTER"):
		entry.ActionType = "INVOKE_FILTER"
	case strings.HasPrefix(entry.ActionType, "RELOAD_BO_FORCE"):
		entry.ActionType = "RELOAD_BO_FORCE"
	case strings.HasPrefix(entry.ActionType, "ID_RELATION"):
		entry.ActionType = "ID_RELATION"
	}
}

// parseStage extracts stage name and performance data.
func parseStage(entry *LogEntry, stageStr string) {
	if braceStart := strings.Index(stageStr, "{"); braceStart >= 0 {
		entry.Stage = stageStr[:braceStart]
		parsePerfData(entry, stageStr[braceStart:])
	} else {
		entry.Stage = stageStr
	}
}

// parsePerfData extracts performance metrics from JSON-like string.
func parsePerfData(entry *LogEntry, perfStr string) {
	perfStr = strings.TrimSpace(perfStr)
	entry.HasPerfData = true
	entry.CostTime = extractIntValue(perfStr, "costTime")
	entry.TotalMemory = extractIntValue(perfStr, "totalMemory")
	entry.FreeMemory = extractIntValue(perfStr, "freeMemory")
}

func extractIntValue(s, key string) int64 {
	// Try quoted JSON format first: "key":value
	quoted := `"` + key + `":`
	idx := strings.Index(s, quoted)
	if idx >= 0 {
		rest := s[idx+len(quoted):]
		return parseLeadingInt(rest)
	}
	// Fallback: unquoted key:value
	unquoted := key + ":"
	idx = strings.Index(s, unquoted)
	if idx >= 0 {
		rest := s[idx+len(unquoted):]
		return parseLeadingInt(rest)
	}
	return 0
}

func parseLeadingInt(s string) int64 {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0
	}
	val, err := strconv.ParseInt(s[:end], 10, 64)
	if err != nil {
		return 0
	}
	return val
}
