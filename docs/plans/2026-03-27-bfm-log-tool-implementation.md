# BFM Log Tool - Implementation Plan

## Prerequisites
- Go 1.26+ ✓
- Node.js 24+ ✓
- npm 11+ ✓

## Phase 1: Project Scaffold

### Step 1.1: Go Backend Project Init
- [ ] `go mod init crm-bfm-log-tool`
- [ ] Install Gin: `go get github.com/gin-gonic/gin`
- [ ] Create directory structure:
  ```
  crm-bfm-log-tool/
  ├── main.go              # Entry point, start HTTP server
  ├── go.mod
  ├── go.sum
  ├── internal/
  │   ├── parser/          # Log parser
  │   │   ├── parser.go    # Main parser logic
  │   │   └── models.go    # Data models
  │   ├── store/           # In-memory store
  │   │   └── store.go
  │   └── handler/         # HTTP handlers
  │       └── handler.go
  ├── web/                 # React frontend (Step 1.2)
  ├── docs/
  └── README.md
  ```

### Step 1.2: React Frontend Project Init
- [ ] `npm create vite@latest web -- --template react-ts`
- [ ] Install dependencies:
  - `antd` - UI components
  - `@ant-design/icons` - Icons
  - `react-window` - Virtual list
  - `zustand` - State management
  - `axios` - HTTP client
- [ ] Configure Vite proxy to Go backend (dev mode)
- [ ] Create basic App layout with Ant Design

### Step 1.3: Go Embed Frontend
- [ ] Build React → `web/dist/`
- [ ] Use `go:embed` to embed `web/dist/` into Go binary
- [ ] Gin serve static files from embed.FS
- [ ] Auto-open browser on start

## Phase 2: Log Parser (Go Backend)

### Step 2.1: Data Models (`internal/parser/models.go`)
- [ ] Define `LogEntry` struct (Level, Timestamp, ClassName, Message, RawLine, LineNumber)
- [ ] Define `TrackEntry` struct (TrackID, TrackGroup, ActionType, ActionName, Stage, PerfData, BusinessData)
- [ ] Define `PerfData` struct (TotalMemory, CostTime, FreeMemory)
- [ ] Define `ParseResult` struct (TotalLines, TrackGroups, Errors, Warnings, TimeRange)

### Step 2.2: Parser Core (`internal/parser/parser.go`)
- [ ] Implement `ParseFile(reader io.Reader) (*ParseResult, error)`
- [ ] Use `bufio.Scanner` with custom buffer (10MB max line length)
- [ ] Line classifier: detect TrackLogger line (`#=#` delimiter) vs standard line
- [ ] Standard line parser: regex `^(DEBUG|INFO|WARN|ERROR)\s+(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+)\s+(\S+)-\s*(.*)$`
- [ ] TrackLogger line parser: split by `#=#`, extract TrackID/Action/Stage/Data
- [ ] TrackID parser: extract group from `custOrder-472672:174443-2` → group `custOrder-472672`
- [ ] PerfData parser: parse `{totalMemory:5712642048, costTime:3541, freeMemory:4519164840}` from stage suffix
- [ ] Timestamp parser: `2006-01-02 15:04:05.000` format

## Phase 3: In-Memory Store & API (Go Backend)

### Step 3.1: Store (`internal/store/store.go`)
- [ ] `LogStore` struct with indices:
  - `entries []LogEntry` - ordered by line number
  - `trackGroups map[string]*TrackGroup` - by track group ID
  - `trackEntries map[string][]int` - track group → entry indices
  - `methodEntries map[string][]int` - BO_METHOD → entry indices
  - `errorEntries []int` - error/warn entry indices
- [ ] `BuildIndices(entries []LogEntry)` - build all indices after parse
- [ ] Query methods with pagination support

### Step 3.2: HTTP Handlers (`internal/handler/handler.go`)
- [ ] `POST /api/upload` - Upload log file, parse, return summary
- [ ] `GET /api/logs` - List logs with pagination, level filter, search
- [ ] `GET /api/logs/:id` - Get single log entry detail
- [ ] `GET /api/tracks` - List track groups with stats
- [ ] `GET /api/tracks/:id` - Get track group detail with entries
- [ ] `GET /api/methods` - List methods with call count
- [ ] `GET /api/methods/:name` - Get method call entries
- [ ] `GET /api/errors` - List error/warning entries
- [ ] `GET /api/stats` - Overall statistics

## Phase 4: React Frontend - UI Components

### Step 4.1: App Shell & Upload
- [ ] Main layout: Sider + Content (Ant Design Layout)
- [ ] File upload component: drag-and-drop zone + file picker
- [ ] Stats bar component: total lines, tracks, methods, errors
- [ ] Zustand store: global state for parsed data

### Step 4.2: Timeline View
- [ ] Virtual-scrolled log table (react-window + Ant Design Table)
- [ ] Columns: Line#, Level (color-coded), Timestamp, Class, Message
- [ ] Level filter: DEBUG/INFO/WARN/ERROR toggles
- [ ] Text search: filter by message content
- [ ] Click row → expand detail drawer

### Step 4.3: Track Chain View
- [ ] Sidebar: list of track groups sorted by time
- [ ] Track detail: expandable tree showing request chain
- [ ] Each node shows: method name, stage, cost time
- [ ] Color coding: green=success, red=error, yellow=warning
- [ ] Click entry → show full business data

### Step 4.4: Method Filter View
- [ ] Dropdown/search for BO_METHOD names
- [ ] Table of method calls: timestamp, trackID, stage, costTime
- [ ] Group by method name with expand/collapse

### Step 4.5: Error Panel
- [ ] Error/warning list with context
- [ ] Red highlight for ERROR, yellow for WARN
- [ ] Click → jump to timeline position
- [ ] Stack trace display (if present in log)

## Phase 5: Polish & Packaging

### Step 5.1: Theme
- [ ] Dark theme (Ant Design dark algorithm)
- [ ] Light theme (Ant Design default)
- [ ] Theme toggle button in header

### Step 5.2: Build & Package
- [ ] `build.sh` / `build.bat`: npm build → go build
- [ ] Single exe output with embedded frontend
- [ ] Auto-open browser on start
- [ ] Graceful shutdown on Ctrl+C

### Step 5.3: Documentation
- [ ] README.md with usage instructions
- [ ] Build instructions

## Execution Order

```
Step 1.1 → Step 1.2 → Step 1.3 → Step 2.1 → Step 2.2 → Step 3.1 → Step 3.2 → Step 4.1 → Step 4.2 → Step 4.3 → Step 4.4 → Step 4.5 → Step 5.1 → Step 5.2
```

Each step is testable independently. After Step 3.2, the backend is complete and testable via curl. After Step 4.2, the core viewing experience works. Steps 4.3-4.5 add the remaining features.
