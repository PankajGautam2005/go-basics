package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

type wordCount struct {
	word  string
	count int
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./cmd/wordfreq <file>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("could not read file:", err)
		os.Exit(1)
	}

	words := strings.FieldsFunc(strings.ToLower(string(data)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
	})

	counts := make(map[string]int)
	for _, w := range words {
		counts[w]++
	}

	list := make([]wordCount, 0, len(counts))
	for w, c := range counts {
		list = append(list, wordCount{w, c})
	}

	slices.SortFunc(list, func(a, b wordCount) int {
		if a.count != b.count {
			return cmp.Compare(b.count, a.count)
		}
		return cmp.Compare(a.word, b.word)
	})

	for i, wc := range list {
		if i == 10 {
			break
		}
		fmt.Printf("%2d. %-15s %d\n", i+1, wc.word, wc.count)
	}
}
