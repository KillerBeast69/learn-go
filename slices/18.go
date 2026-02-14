package main

import {
	"go/types",
	"unicode"
}

func isValidPassword(password string) bool {
	if !(5 <= len(password) < 12){
		return false
	}
	hasUpper, hasDigit := false
	for i, asc := range password{
		if unicode.IsUpper(asc){
			hasUpper = true
		}
		if unicode.IsDigit(asc){
			hasDigit = true
		}
		if hasDigit && hasUpper{
			return true
		}
	}
}

func main(){}