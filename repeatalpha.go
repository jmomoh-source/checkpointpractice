package main

import (
	"fmt"
	"strings"
)

func RepeatAlpha(s string) string {
	var r strings.Builder
	for _, c := range s {
		n := 1
		if c >= 'a' && c <= 'z' { n = int(c-'a'+1) }
		if c >= 'A' && c <= 'Z' { n = int(c-'A'+1) }
		for i := 0; i < n; i++ { r.WriteRune(c) }
	}
	return r.String()
}

func main() {
	fmt.Println(RepeatAlpha("abc"))
	fmt.Println(RepeatAlpha("Choumi."))
	fmt.Println(RepeatAlpha(""))
	fmt.Println(RepeatAlpha("abacadaba 01!"))
}
