package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"dupdetector/internal/detector"
	"dupdetector/internal/filewalker"
	"dupdetector/internal/report"
	"dupdetector/internal/tokenizer"
)

type Config struct {
	SrcDir     string
	WindowSize int
	MinLines   int
	MinCount   int
	OutputHTML string
	IgnoreFile string
	TopN       int
}

func main() {
	cfg := parseFlags()

	ignorePatterns, err := filewalker.LoadIgnorePatterns(cfg.IgnoreFile, cfg.SrcDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: loading ignore patterns: %v\n", err)
	}

	files, err := filewalker.WalkFiles(cfg.SrcDir, ignorePatterns)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error walking files: %v\n", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		fmt.Println("No supported files found.")
		return
	}

	fmt.Printf("Processing %d files...\n", len(files))

	fileTokens, err := tokenizer.ProcessFiles(files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error tokenizing files: %v\n", err)
		os.Exit(1)
	}

	d := detector.NewDetector(cfg.WindowSize, cfg.MinLines, cfg.MinCount)
	groups := d.Detect(fileTokens)

	if len(groups) == 0 {
		fmt.Println("No duplicate code blocks found.")
		return
	}

	if cfg.TopN > 0 && len(groups) > cfg.TopN {
		fmt.Printf("Limiting output to top %d groups (total %d)\n\n", cfg.TopN, len(groups))
		groups = groups[:cfg.TopN]
	}

	report.PrintConsoleReport(groups, cfg.MinCount)

	if cfg.OutputHTML != "" {
		err = report.GenerateHTMLReport(groups, cfg.OutputHTML)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating HTML report: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\nHTML report generated: %s\n", cfg.OutputHTML)
	}
}

func parseFlags() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.SrcDir, "src", ".", "Source directory to scan")
	flag.IntVar(&cfg.WindowSize, "window", 10, "Sliding window size in lines")
	flag.IntVar(&cfg.MinLines, "min-lines", 5, "Minimum number of lines for a duplicate block")
	flag.IntVar(&cfg.MinCount, "min-count", 2, "Minimum number of occurrences to report")
	flag.StringVar(&cfg.OutputHTML, "output-html", "", "Path to output HTML report")
	flag.StringVar(&cfg.IgnoreFile, "ignore-file", ".dupignore", "Path to ignore patterns file")
	flag.IntVar(&cfg.TopN, "top-n", 50, "Only output top N duplicate groups")

	flag.Parse()

	absSrc, err := filepath.Abs(cfg.SrcDir)
	if err == nil {
		cfg.SrcDir = absSrc
	}

	if cfg.MinLines < 3 {
		cfg.MinLines = 3
	}
	if cfg.WindowSize < cfg.MinLines {
		cfg.WindowSize = cfg.MinLines
	}
	if cfg.MinCount < 2 {
		cfg.MinCount = 2
	}
	if cfg.TopN < 1 {
		cfg.TopN = 50
	}

	return cfg
}
