package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"crm-bfm-log-tool/internal/parser"
	"crm-bfm-log-tool/internal/store"
)

func main() {
	dir := "bfmlogDir"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read dir %s: %v\n", dir, err)
		os.Exit(1)
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".log") {
			continue
		}
		analyzeFile(dir + "/" + e.Name())
	}
}

func analyzeFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open %s: %v\n", path, err)
		return
	}
	defer f.Close()

	entries, stats, err := parser.Parse(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse %s: %v\n", path, err)
		return
	}

	s := store.New()
	s.Load(entries, stats)

	groups := s.GetTrackGroups()

	fmt.Printf("\n=== %s ===\n", path)
	fmt.Printf("Total lines: %d | Parsed entries: %d\n", stats.TotalLines, len(entries))

	// Count levels from entries since ParseResult may not have them
	debugC, infoC, warnC, errC := 0, 0, 0, 0
	for _, e := range entries {
		switch e.Level {
		case "DEBUG":
			debugC++
		case "INFO":
			infoC++
		case "WARN":
			warnC++
		case "ERROR":
			errC++
		}
	}
	fmt.Printf("DEBUG=%d INFO=%d WARN=%d ERROR=%d\n", debugC, infoC, warnC, errC)
	fmt.Printf("TrackGroups: %d\n", len(groups))

	if len(groups) == 0 {
		return
	}

	// Entry count distribution
	entryCounts := make([]int, 0, len(groups))
	maxEntries := 0
	maxGroupName := ""
	for _, g := range groups {
		entryCounts = append(entryCounts, g.EntryCount)
		if g.EntryCount > maxEntries {
			maxEntries = g.EntryCount
			maxGroupName = g.TrackID
		}
	}
	sort.Ints(entryCounts)

	fmt.Printf("\nTrackGroup entry counts:\n")
	fmt.Printf("  Min: %d | Max: %d (%s) | Median: %d\n",
		entryCounts[0], maxEntries, maxGroupName, entryCounts[len(entryCounts)/2])
	if len(entryCounts) > 4 {
		p90 := entryCounts[int(float64(len(entryCounts))*0.9)]
		p95 := entryCounts[int(float64(len(entryCounts))*0.95)]
		p99 := entryCounts[int(float64(len(entryCounts))*0.99)]
		fmt.Printf("  P90: %d | P95: %d | P99: %d\n", p90, p95, p99)
	}

	// Distribution buckets
	fmt.Printf("  Distribution: ")
	buckets := map[string]int{}
	for _, c := range entryCounts {
		switch {
		case c <= 5:
			buckets["1-5"]++
		case c <= 10:
			buckets["6-10"]++
		case c <= 20:
			buckets["11-20"]++
		case c <= 50:
			buckets["21-50"]++
		case c <= 100:
			buckets["51-100"]++
		case c <= 200:
			buckets["101-200"]++
		default:
			buckets["200+"]++
		}
	}
	for _, k := range []string{"1-5", "6-10", "11-20", "21-50", "51-100", "101-200", "200+"} {
		if v, ok := buckets[k]; ok {
			fmt.Printf("%s:%d  ", k, v)
		}
	}
	fmt.Println()

	// Top 10 largest groups
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].EntryCount > groups[j].EntryCount
	})
	fmt.Printf("\nTop 10 largest TrackGroups:\n")
	for i, g := range groups {
		if i >= 10 {
			break
		}
		errFlag := ""
		if g.HasError {
			errFlag = " [ERROR]"
		}
		warnFlag := ""
		if g.HasWarn {
			warnFlag = " [WARN]"
		}
		fmt.Printf("  %2d. %-40s %3d entries  %6dms%s%s\n",
			i+1, g.TrackID, g.EntryCount, g.DurationMs, errFlag, warnFlag)
	}

	// Stage distribution
	stageCounts := map[string]int{}
	actionTypeCounts := map[string]int{}
	for _, e := range entries {
		if e.IsTracked {
			stageCounts[e.Stage]++
			actionTypeCounts[e.ActionType]++
		}
	}
	fmt.Printf("\nStage distribution:\n")
	for k, v := range stageCounts {
		fmt.Printf("  %-15s %d\n", k, v)
	}
	fmt.Printf("ActionType distribution:\n")
	for k, v := range actionTypeCounts {
		fmt.Printf("  %-20s %d\n", k, v)
	}

	// BusinessData sizes
	fmt.Printf("\nBusinessData size distribution:\n")
	bdSizes := make([]int, 0)
	maxBD := 0
	maxBDName := ""
	for _, e := range entries {
		if e.IsTracked && len(e.BusinessData) > 0 {
			bdSizes = append(bdSizes, len(e.BusinessData))
			if len(e.BusinessData) > maxBD {
				maxBD = len(e.BusinessData)
				maxBDName = fmt.Sprintf("%s:%s", e.ActionType, e.ActionName)
			}
		}
	}
	if len(bdSizes) > 0 {
		sort.Ints(bdSizes)
		total := 0
		for _, sz := range bdSizes {
			total += sz
		}
		fmt.Printf("  Count: %d | Total: %.1f KB | Min: %d B | Median: %d B | Max: %d B (%s)\n",
			len(bdSizes), float64(total)/1024, bdSizes[0], bdSizes[len(bdSizes)/2], maxBD, maxBDName)
		fmt.Printf("  P90: %d B | P95: %d B | P99: %d B\n",
			bdSizes[int(float64(len(bdSizes))*0.9)],
			bdSizes[int(float64(len(bdSizes))*0.95)],
			bdSizes[int(float64(len(bdSizes))*0.99)])
	}

	// Sample businessData formats
	fmt.Printf("\nSample BusinessData (first 200 chars):\n")
	seen := map[string]bool{}
	count := 0
	for _, e := range entries {
		if e.IsTracked && len(e.BusinessData) > 0 && !seen[e.ActionType+":"+e.ActionName] {
			seen[e.ActionType+":"+e.ActionName] = true
			bd := e.BusinessData
			if len(bd) > 200 {
				bd = bd[:200] + "..."
			}
			fmt.Printf("  [%s:%s stage=%s] %s\n", e.ActionType, e.ActionName, e.Stage, bd)
			count++
			if count >= 5 {
				break
			}
		}
	}
}
