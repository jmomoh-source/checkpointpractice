package main 

import "fmt"

func CamelToSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	// check for invalid camelCase
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || (s[i] > 'Z' && s[i] < 'a') || s[i] > 'z' {
			return s // contains numbers or punctuation
		}
		if i > 0 && s[i] >= 'A' && s[i] <= 'Z' && s[i-1] >= 'A' && s[i-1] <= 'Z' {
			return s // two uppercase in a row
		}
	}
	if s[len(s)-1] >= 'A' && s[len(s)-1] <= 'Z' {
		return s // ends with uppercase
	}

	// convert valid camelCase to snake_case
	r := ""
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			if i != 0 {
				r += "_"
			}
			r += string(c)
		} else {
			r += string(c)
		}
	}
	return r
}

func main() {
	fmt.Println(CamelToSnakeCase("HelloWorld"))
	fmt.Println(CamelToSnakeCase("helloWorld"))
	fmt.Println(CamelToSnakeCase("camelCase"))
	fmt.Println(CamelToSnakeCase("CAMELtoSnackCASE"))
	fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
	fmt.Println(CamelToSnakeCase("hey2"))
}
