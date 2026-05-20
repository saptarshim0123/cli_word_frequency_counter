package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func loadStopWords(path string) (map[string]bool, error){
	stopwords := make(map[string]bool)
	if path == "" {
		return stopwords, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open stopwords file: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		word := strings.TrimSpace(strings.ToLower(scanner.Text()))
		if word != "" {
			stopwords[word] = true
		}
	}
	return stopwords, err
}

func readWords(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open file: %w", err)
	}
	defer f.Close()

	var words []string
	scanner := bufio.NewScanner(f)

	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		word := scanner.Text()
		word = cleanWord(word)
		if word != "" {
			words = append(words, strings.ToLower(word))
		}
	}

	return words, scanner.Err()
}

func cleanWord(w string) string {
	return strings.TrimFunc(w, func(r rune) bool {
		return !('a' <= r && r <= 'z') && ('A' <= r && 'Z' <= r)
	})
}