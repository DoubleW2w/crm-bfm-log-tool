package parser

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

const sampleLine1 = `DEBUG 2026-03-27 17:44:47.208 c.z.z.b.m.utils.BCMessageContext- BCMessageContext end, clear messageMap, commonDataId: [d2BDjCwgXymjUEEqB7Zmt1WYLdfCtqWu].`

const sampleLine2 = `DEBUG 2026-03-27 17:44:47.202 c.z.z.b.tools.track.TrackLoggerUtils- #=#custOrder-472672:174443-2#=#BO_METHOD:SubmitOrder#=#end{"totalMemory":5712642048,"costTime":3541,"freeMemory":4519164840}#=#{}`

const sampleLine3 = `DEBUG 2026-03-27 17:44:47.334 c.z.z.b.tools.track.TrackLoggerUtils- #=#custOrder-472672:174443-2#=#NEXT:#=#end{"totalMemory":5712642048,"costTime":3950,"freeMemory":4517947416}#=#{"fullResponse":"data..."}`

const sampleLine4 = `DEBUG 2026-03-27 17:44:48.575 c.z.z.b.tools.track.TrackLoggerUtils- #=#custOrder-472672:174448-3#=#BO_METHOD:UpdateGoodsStateToSold#=#call_begin{"totalMemory":5712642048,"freeMemory":4447791528}#=#{}`

const sampleLine5 = `ERROR 2026-03-27 17:44:48.999 c.z.z.b.a.b.i.bll.BusiOrderManager- Failed to process order: connection timeout`

func TestParseStandardLine(t *testing.T) {
	entry, ok := parseLine(sampleLine1, 1)
	if !ok {
		t.Fatal("Failed to parse standard line")
	}
	if entry.Level != "DEBUG" {
		t.Errorf("Level = %q, want DEBUG", entry.Level)
	}
	if entry.ClassName != "c.z.z.b.m.utils.BCMessageContext" {
		t.Errorf("ClassName = %q", entry.ClassName)
	}
	if entry.IsTracked {
		t.Error("Should not be tracked")
	}
}

func TestParseTrackLine_BOMethod(t *testing.T) {
	entry, ok := parseLine(sampleLine2, 2)
	if !ok {
		t.Fatal("Failed to parse track line")
	}
	if !entry.IsTracked {
		t.Fatal("Should be tracked")
	}
	if entry.TrackID != "custOrder-472672:174443-2" {
		t.Errorf("TrackID = %q", entry.TrackID)
	}
	if entry.TrackGroup != "custOrder-472672" {
		t.Errorf("TrackGroup = %q", entry.TrackGroup)
	}
	if entry.ActionType != "BO_METHOD" {
		t.Errorf("ActionType = %q", entry.ActionType)
	}
	if entry.ActionName != "SubmitOrder" {
		t.Errorf("ActionName = %q", entry.ActionName)
	}
	if entry.Stage != "end" {
		t.Errorf("Stage = %q", entry.Stage)
	}
	if !entry.HasPerfData {
		t.Fatal("Should have perf data")
	}
	if entry.CostTime != 3541 {
		t.Errorf("CostTime = %d, want 3541", entry.CostTime)
	}
	if entry.TotalMemory != 5712642048 {
		t.Errorf("TotalMemory = %d", entry.TotalMemory)
	}
}

func TestParseTrackLine_Next(t *testing.T) {
	entry, ok := parseLine(sampleLine3, 3)
	if !ok {
		t.Fatal("Failed to parse NEXT line")
	}
	if entry.ActionType != "NEXT" {
		t.Errorf("ActionType = %q, want NEXT", entry.ActionType)
	}
	if entry.CostTime != 3950 {
		t.Errorf("CostTime = %d, want 3950", entry.CostTime)
	}
	if entry.BusinessData == "" {
		t.Error("BusinessData should not be empty")
	}
}

func TestParseTrackLine_AnotherMethod(t *testing.T) {
	entry, ok := parseLine(sampleLine4, 4)
	if !ok {
		t.Fatal("Failed to parse track line")
	}
	if entry.ActionType != "BO_METHOD" {
		t.Errorf("ActionType = %q", entry.ActionType)
	}
	if entry.ActionName != "UpdateGoodsStateToSold" {
		t.Errorf("ActionName = %q", entry.ActionName)
	}
	if entry.Stage != "call_begin" {
		t.Errorf("Stage = %q", entry.Stage)
	}
}

func TestParseErrorLine(t *testing.T) {
	entry, ok := parseLine(sampleLine5, 5)
	if !ok {
		t.Fatal("Failed to parse error line")
	}
	if entry.Level != "ERROR" {
		t.Errorf("Level = %q, want ERROR", entry.Level)
	}
	if entry.IsTracked {
		t.Error("Error line should not be tracked")
	}
}

func TestParseFullFile(t *testing.T) {
	input := strings.Join([]string{sampleLine1, sampleLine2, sampleLine3, sampleLine4, sampleLine5}, "\n")
	entries, result, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 5 {
		t.Errorf("Got %d entries, want 5", len(entries))
	}
	if result.TotalLines != 5 {
		t.Errorf("TotalLines = %d", result.TotalLines)
	}
	if result.DebugCount != 4 {
		t.Errorf("DebugCount = %d, want 4", result.DebugCount)
	}
	if result.ErrorCount != 1 {
		t.Errorf("ErrorCount = %d, want 1", result.ErrorCount)
	}
	if result.TimeStart == nil || result.TimeEnd == nil {
		t.Error("TimeStart/TimeEnd should be set")
	}

	// Print summary
	fmt.Printf("Parse result: %d entries, Debug=%d, Error=%d\n", len(entries), result.DebugCount, result.ErrorCount)
	fmt.Printf("Time range: %s → %s\n",
		result.TimeStart.Format(time.RFC3339Nano),
		result.TimeEnd.Format(time.RFC3339Nano))
	for _, e := range entries {
		tracked := ""
		if e.IsTracked {
			tracked = fmt.Sprintf(" [TRACK] %s %s:%s stage=%s cost=%d",
				e.TrackID, e.ActionType, e.ActionName, e.Stage, e.CostTime)
		}
		fmt.Printf("  #%d %s %s %s%s\n", e.ID, e.Level, e.Timestamp.Format("15:04:05.000"), e.ClassName, tracked)
	}
}

func TestExtractTrackGroup(t *testing.T) {
	tests := []struct {
		trackID string
		want    string
	}{
		{"custOrder-472672:174443-2", "custOrder-472672"},
		{"174448-1", "174448"},
		{"custOrder-472672", "custOrder"},
	}
	for _, tt := range tests {
		got := extractTrackGroup(tt.trackID)
		if got != tt.want {
			t.Errorf("extractTrackGroup(%q) = %q, want %q", tt.trackID, got, tt.want)
		}
	}
}

func TestExtractIntValue(t *testing.T) {
	tests := []struct {
		s    string
		key  string
		want int64
	}{
		{`{"totalMemory":5712642048,"costTime":3541,"freeMemory":4519164840}`, "costTime", 3541},
		{`{"totalMemory":5712642048,"costTime":3541,"freeMemory":4519164840}`, "totalMemory", 5712642048},
		{`{"totalMemory":5712642048,"costTime":3541,"freeMemory":4519164840}`, "freeMemory", 4519164840},
		{`{"costTime":0}`, "costTime", 0},
		{`no data here`, "costTime", 0},
	}
	for _, tt := range tests {
		got := extractIntValue(tt.s, tt.key)
		if got != tt.want {
			t.Errorf("extractIntValue(%q, %q) = %d, want %d", tt.s, tt.key, got, tt.want)
		}
	}
}
