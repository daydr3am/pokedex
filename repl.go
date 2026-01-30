package main

import "strings"

func cleanInput(text string) []string {
	trimmedString := strings.Trim(text, " ")
	lowerCase := strings.ToLower(trimmedString)
	splittedString := strings.Split(lowerCase, " ")

	var res []string
	for _, canidate := range splittedString {
		if canidate != "" {
			res = append(res, canidate)
		}
	}

	return res
}
