package main

import (
	"fmt"
	"strings"
)

func cleanInput(text string) []string {
	var sl_text []string
	for v := range strings.SplitSeq(text, " ") {
		if v == "" {
			continue
		}
		sl_text = append(sl_text, strings.ToLower(v))
	}
	fmt.Println("cI return:", sl_text)
	return sl_text
}
