package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/kelly-leon/deadlinks/internal/checker"
	"github.com/kelly-leon/deadlinks/internal/report"
	"github.com/kelly-leon/deadlinks/internal/scanner"
)

func main() {
	root := flag.String("root", ".", "Root directory to scan")
	ci := flag.Bool("ci", false, "Exit with code 1 if dead links are found")
	flag.Parse()

	fmt.Printf("🔍 Scanning for markdown files in %s...\n", *root)
	links, err := scanner.ExtractLinks(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Scan failed: %v\n", err)
		os.Exit(1)
	}

	if len(links) == 0 {
		fmt.Println("✅ No URLs found.")
		return
	}

	fmt.Printf("🔗 Found %d unique URLs. Checking...\n\n", len(links))

	deadLinks := checker.CheckLinks(links, 10, 10)

	report.Print(deadLinks)

	if *ci && len(deadLinks) > 0 {
		os.Exit(1)
	}
}
