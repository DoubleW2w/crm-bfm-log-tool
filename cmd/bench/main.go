package main

import (
	"fmt"
	"os"
	"time"

	"crm-bfm-log-tool/internal/parser"
)

func main() {
	path := os.Args[1]
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	start := time.Now()
	entries, result, err := parser.Parse(f)
	elapsed := time.Since(start)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Parsed %d lines in %v (%d entries)\n", result.TotalLines, elapsed, len(entries))

	tracked := 0
	groups := map[string]int{}
	methods := map[string]int{}
	for _, e := range entries {
		if e.IsTracked {
			tracked++
			groups[e.TrackGroup]++
			if e.ActionType == "BO_METHOD" && e.ActionName != "" {
				methods[e.ActionName]++
			}
		}
	}

	fmt.Printf("  Tracked: %d, Track groups: %d, Methods: %d\n", tracked, len(groups), len(methods))
	fmt.Printf("  Top track groups:\n")
	for g, c := range groups {
		fmt.Printf("    %s: %d entries\n", g, c)
	}
	fmt.Printf("  Top methods:\n")
	for m, c := range methods {
		fmt.Printf("    %s: %d calls\n", m, c)
	}

	_ = time.Now() // suppress unused
}
