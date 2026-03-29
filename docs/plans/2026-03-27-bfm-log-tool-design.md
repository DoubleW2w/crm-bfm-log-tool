# BFM Log Tool - Design Document

## Overview

A high-performance BFM (Business Flow Management) log analysis tool for ZSmart CRM platform. Replaces the legacy Eclipse RCP tool with a modern Go + React web application.

## Background

The original CRM-BFM-TOOLS is an Eclipse RCP desktop application (58MB JAR, 129 dependencies, 2012-era) used to analyze BFM business flow execution logs. This tool extracts only the log parsing functionality and rebuilds it with modern technology for better performance and usability.

## Requirements

### Input
- BFM log files (plain text, ~10MB each)
- Single file mode (user manually downloads log to local machine)
- Load via file selection or drag-and-drop
- Fixed log format (BFM-specific)

### Core Features (4 capabilities)

1. **Request Chain Tracking** - Group log entries by TrackID (e.g., `custOrder-472672`), visualize the complete request lifecycle
2. **Timeline View** - Chronological display of all log events with performance metrics
3. **Method Filter/Search** - Filter by BO_METHOD name, quickly find specific method calls and their I/O
4. **Error/Exception Detection** - Highlight ERROR/WARN entries, quick navigation to anomalies

### Deployment
- Single executable (Go binary with embedded React frontend)
- Double-click to run, auto-open browser
- No external dependencies

## Log Format Analysis

### Standard Log Line
```
LEVEL TIMESTAMP CLASSNAME- MESSAGE
```
Example:
```
DEBUG 2026-03-27 17:44:47.208 c.z.z.b.m.utils.BCMessageContext- BCMessageContext end, clear messageMap, commonDataId: [d2BDjCwgXymjUEEqB7Zmt1WYLdfCtqWu].
```

### TrackLogger Structured Line
The key format for request tracing. Uses `#=#` as delimiter:
```
LEVEL TIMESTAMP TrackLoggerUtils- #=#TRACK_ID#=#ACTION_TYPE#=#STAGE{perf}#=#DATA
```

Fields:
- **TRACK_ID**: `custOrder-472672:174443-2` (BusinessObject-OrderID:Timestamp-Sequence)
- **ACTION_TYPE**: `BO_METHOD:SubmitOrder`, `NEXT:`, `EVENT:CUST_ORDER(OnReload)`, `INVOKE_FILTER:SADivideService`
- **STAGE**: `begin`, `end`, `call_begin`, `call_end`, `debug`
- **Performance**: `{totalMemory:5712642048, costTime:3541, freeMemory:4519164840}`
- **DATA**: Business context (can be extremely large, up to hundreds of KB per line)

### Log Levels
- DEBUG (vast majority)
- INFO
- WARN
- ERROR

### Key Patterns
- `BO_METHOD:XXX` = Business Object method invocation
- `NEXT:` = Flow page navigation
- `EVENT:XXX` = Business event trigger
- `INVOKE_FILTER:XXX` = Service filter invocation
- `RELOAD_BO_FORCE:XXX` = Force reload business object
- `ID_RELATION` = ID mapping records

## Architecture

```
┌──────────────────────────────────────────┐
│           Browser (React SPA)            │
│  ┌─────────┬──────────┬───────────────┐  │
│  │ File    │ Timeline │ Track Chain   │  │
│  │ Upload  │ View     │ View          │  │
│  ├─────────┼──────────┼───────────────┤  │
│  │ Method  │ Error    │ Search/       │  │
│  │ Filter  │ Panel    │ Statistics    │  │
│  └─────────┴──────────┴───────────────┘  │
└──────────────┬───────────────────────────┘
               │ HTTP API (JSON)
┌──────────────▼───────────────────────────┐
│          Go HTTP Server (Gin)            │
│  ┌────────────────────────────────────┐  │
│  │  Log Parser                        │  │
│  │  - Line scanner                    │  │
│  │  - TrackLogger #=# parser          │  │
│  │  - Standard log regex parser       │  │
│  ├────────────────────────────────────┤  │
│  │  In-Memory Store                   │  │
│  │  - []LogEntry (ordered)            │  │
│  │  - map[trackID][]LogEntry          │  │
│  │  - map[boMethod][]LogEntry         │  │
│  │  - []LogEntry (errors/warnings)    │  │
│  ├────────────────────────────────────┤  │
│  │  API Handlers                      │  │
│  │  POST /api/upload                  │  │
│  │  GET  /api/logs                    │  │
│  │  GET  /api/logs/:id                │  │
│  │  GET  /api/tracks                  │  │
│  │  GET  /api/tracks/:id              │  │
│  │  GET  /api/methods                 │  │
│  │  GET  /api/errors                  │  │
│  │  GET  /api/stats                   │  │
│  └────────────────────────────────────┘  │
└──────────────────────────────────────────┘
```

## Tech Stack

### Backend (Go)
| Component | Choice | Reason |
|-----------|--------|--------|
| HTTP Framework | **Gin** | Lightweight, fast, well-documented |
| Frontend Embed | **go:embed** | Embed React build into Go binary |
| Log Parsing | **bufio.Scanner** | Efficient line-by-line scanning |
| Regex | **regexp** | Pre-compiled regex for log line parsing |

### Frontend (React + TypeScript)
| Component | Choice | Reason |
|-----------|--------|--------|
| Framework | **React 18 + TypeScript** | Strong ecosystem, type safety |
| Build Tool | **Vite** | Fast dev server, optimized builds |
| UI Library | **Ant Design 5** | Rich table/tree/timeline components |
| Virtual List | **react-window** | Handle tens of thousands of log lines |
| State Management | **Zustand** | Simple, lightweight |
| HTTP Client | **fetch API** | No extra dependency needed |

## Data Models

### Go Structs

```go
type LogEntry struct {
    ID          int64     `json:"id"`
    Level       string    `json:"level"`       // DEBUG, INFO, WARN, ERROR
    Timestamp   time.Time `json:"timestamp"`
    ClassName   string    `json:"className"`
    Message     string    `json:"message"`
    RawLine     string    `json:"rawLine"`
    LineNumber  int       `json:"lineNumber"`

    // TrackLogger specific fields
    IsTracked   bool      `json:"isTracked"`
    TrackID     string    `json:"trackId"`      // e.g., "custOrder-472672:174443-2"
    TrackGroup  string    `json:"trackGroup"`   // e.g., "custOrder-472672"
    ActionType  string    `json:"actionType"`   // BO_METHOD, NEXT, EVENT, INVOKE_FILTER
    ActionName  string    `json:"actionName"`   // SubmitOrder, CheckNeedPaymentCounter
    Stage       string    `json:"stage"`        // begin, end, call_begin, call_end, debug
    PerfData    *PerfData `json:"perfData,omitempty"`
    BusinessData string   `json:"businessData,omitempty"`
}

type PerfData struct {
    TotalMemory int64 `json:"totalMemory"`
    CostTime    int64 `json:"costTime"`     // milliseconds
    FreeMemory  int64 `json:"freeMemory"`
}
```

### API Response Models

```go
type UploadResponse struct {
    TotalLines   int            `json:"totalLines"`
    TrackGroups  int            `json:"trackGroups"`
    Methods      int            `json:"methods"`
    Errors       int            `json:"errors"`
    Warnings     int            `json:"warnings"`
    TimeRange    [2]time.Time   `json:"timeRange"`
}

type TrackGroup struct {
    TrackID     string `json:"trackId"`     // "custOrder-472672"
    EntryCount  int    `json:"entryCount"`
    StartTime   string `json:"startTime"`
    EndTime     string `json:"endTime"`
    Duration    int64  `json:"duration"`    // ms
    HasError    bool   `json:"hasError"`
    Methods     []string `json:"methods"`
}
```

## UI Layout

```
┌─────────────────────────────────────────────────────────────┐
│  BFM Log Tool    [Upload File] [theme toggle]    [v1.0]    │
├─────────────────────────────────────────────────────────────┤
│ ┌─ Stats Bar ──────────────────────────────────────────────┐ │
│ │ Total: 1234 lines │ Tracks: 15 │ Methods: 23 │ Err: 3  │ │
│ └─────────────────────────────────────────────────────────┘ │
│ ┌─ Sidebar ──────┐  ┌─ Main Content ─────────────────────┐ │
│ │ [Timeline]      │  │                                    │ │
│ │ [Track Groups]  │  │  (Tab content based on selection)  │ │
│ │ [Methods]       │  │                                    │ │
│ │ [Errors]        │  │  Timeline / Track Detail /         │ │
│ │                 │  │  Method List / Error Detail        │ │
│ │ Search box      │  │                                    │ │
│ │ Level filter    │  │                                    │ │
│ └─────────────────┘  └───────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### Key UI Components

1. **File Upload Area** - Drag-and-drop zone with file picker fallback
2. **Stats Bar** - Quick overview of loaded file (total lines, track count, error count)
3. **Sidebar Navigation** - Switch between Timeline, Track Groups, Methods, Errors views
4. **Timeline View** - Virtual-scrolled table with all log entries, sortable/filterable
5. **Track Detail View** - Tree-like display of a request chain with expand/collapse
6. **Method List View** - Grouped by BO_METHOD, showing input/output data
7. **Error Panel** - Highlighted ERROR/WARN entries with context
8. **Detail Drawer** - Slide-out panel showing full log entry details (for long BusinessData)

## Implementation Phases

### Phase 1: MVP (Core parsing + basic viewing)
- Go: File upload + log parser + basic API
- React: File upload UI + raw log table + level filter
- Deliverable: Can load a log file and browse entries

### Phase 2: Track Chain Tracking
- Go: TrackID grouping + track chain API
- React: Track group sidebar + chain detail view
- Deliverable: Can click a TrackID and see the full request chain

### Phase 3: Method Search + Error Detection
- Go: Method indexing + error filtering API
- React: Method filter + search box + error highlight panel
- Deliverable: Full 4-feature tool

### Phase 4: Polish
- Dark/Light theme toggle
- Performance optimization (virtual scrolling for large data)
- Statistics dashboard
- Export functionality

## Performance Considerations

- **10MB file** ~ 50,000-100,000 log lines
- Go parsing: expected < 2 seconds
- Frontend: virtual scrolling (react-window) handles 100K+ rows smoothly
- In-memory storage: ~200-500MB for 10MB log (with parsed fields)
- API pagination for large result sets (default 100 entries per page)
