package parser

import "time"

// LogEntry represents a single parsed log line.
type LogEntry struct {
	ID         int64     `json:"id"`
	Level      string    `json:"level"`     // DEBUG, INFO, WARN, ERROR
	Timestamp  time.Time `json:"timestamp"`
	ClassName  string    `json:"className"` // e.g. "c.z.z.b.tools.track.TrackLoggerUtils"
	Message    string    `json:"message"`
	RawLine    string    `json:"rawLine"`
	LineNumber int       `json:"lineNumber"`

	// TrackLogger specific fields (populated when IsTracked is true)
	IsTracked    bool   `json:"isTracked"`
	TrackID      string `json:"trackId,omitempty"`      // e.g. "custOrder-472672:174443-2"
	TrackGroup   string `json:"trackGroup,omitempty"`   // e.g. "custOrder-472672"
	ActionType   string `json:"actionType,omitempty"`   // BO_METHOD, NEXT, EVENT, INVOKE_FILTER, RELOAD_BO_FORCE, ID_RELATION
	ActionName   string `json:"actionName,omitempty"`   // e.g. "SubmitOrder", "CheckNeedPaymentCounter"
	Stage        string `json:"stage,omitempty"`        // "begin", "end", "call_begin", "call_end", "debug"
	BusinessData string `json:"businessData,omitempty"` // business context data

	// Performance data (extracted from stage suffix)
	HasPerfData bool  `json:"hasPerfData"`
	CostTime    int64 `json:"costTime"`    // milliseconds
	TotalMemory int64 `json:"totalMemory"` // bytes
	FreeMemory  int64 `json:"freeMemory"`  // bytes
}

// ParseResult holds the result of parsing a log file.
type ParseResult struct {
	TotalLines  int        `json:"totalLines"`
	DebugCount  int        `json:"debugCount"`
	InfoCount   int        `json:"infoCount"`
	WarnCount   int        `json:"warnCount"`
	ErrorCount  int        `json:"errorCount"`
	TrackCount  int        `json:"trackCount"`  // populated by store after indexing
	MethodCount int        `json:"methodCount"` // populated by store after indexing
	TimeStart   *time.Time `json:"timeStart,omitempty"`
	TimeEnd     *time.Time `json:"timeEnd,omitempty"`
}

// PaginatedResult is a generic paginated response.
type PaginatedResult struct {
	Items    interface{} `json:"items"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}
