package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func printResults(ranks []WordCount) {
	fmt.Printf("\n%-5s %-20s %s\n", "#", "Word", "Count")
	fmt.Println(strings.Repeat("-", 32))
	for i, wc := range ranks {
		fmt.Printf("%-5d %-20s %d\n", i+1, wc.Word, wc.Count)
	}
	fmt.Println()
}

func main() {
	filePath := flag.String("file", "", "Path to the text file (required)")
	topN := flag.Int("top", 10, "Number of top words to display")
	ignorePath := flag.String("ignore", "", "Path to the stopwards file (optional)")
	flag.Parse()

	if *filePath == "" {
		fmt.Fprintln(os.Stderr, "error: -file flag is required")
		flag.Usage()
		os.Exit(1)
	}

	stopwords, err := loadStopWords(*ignorePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	words, err := readWords(*filePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	freq := countFrequencies(words, stopwords)
	ranks := rankWords(freq, *topN)
	printResults(ranks)
}
