package main

import "fmt"(s string) string {
	stsrt := 0
	for start < len(s) && s[start] == '' {
		start++
	}
	end := start
	for end < len(s) && s[end] != '' {
		end++
	}
	return s[start:end] +"\n"
	