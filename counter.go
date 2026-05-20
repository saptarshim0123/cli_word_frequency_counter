package main

import "sort"

type WordCount struct {
	Word  string
	Count int
}

func rankWords(freq map[string]int, topN int) []WordCount {
	ranks := make([]WordCount, 0, len(freq))

	for word, count := range freq {
		ranks = append(ranks, WordCount{word, count})
	}

	sort.Slice(ranks, func(i, j int) bool {
		if ranks[i].Count != ranks[j].Count {
			return ranks[i].Count > ranks[j].Count
		}
		return ranks[i].Word < ranks[j].Word
	})

	if topN > len(ranks) {
		topN = len(ranks)
	}
	return ranks[:topN]
}

func countFrequencies(words []string, stopwords map[string]bool) map[string]int {
	freq := make(map[string]int)

	for _, word := range words {
		if stopwords[word] {
			continue
		}
		freq[word]++
	}
	return freq
}
