package main

import (
	"fmt"
	"strings"
)

func countWords(text string) int {
	words := strings.Fields(text)
	return len(words)
}

func main() {
	sample := "Hello, this is a text analyzer1111"
	fmt.Printf("Text: %s\nWord count: %d\n", sample, countWords(sample))
}
