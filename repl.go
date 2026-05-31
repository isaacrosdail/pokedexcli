package main

import (
	//"fmt"
	"strings"
)

func cleanInput(text string) []string {
	// input: "  hello world   " -> ["hello", "world"]
	// Need to trim whitespace, split on spaces -> jam into []string?
	//fmt.Println(strings.Fields(text))
	lowerCased := strings.ToLower(text)
	split := strings.Fields(lowerCased)
	return split
}

