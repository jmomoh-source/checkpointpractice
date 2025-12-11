package main

import "fmt"

func PrintIf(str string) string {
	if str == 0 {
		return "G\n"
	}
	if len(str) < 3 {
		return "G\n"
	} else {
		return "Invalid Input\n"
	}
}