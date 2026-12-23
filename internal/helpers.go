package internal

import "math/rand"

func RandomNumerics(digits int) []int {
	result := []int{}

	for range digits {
		result = append(result, rand.Intn(10))
	}

	return result
}

func RandomAlphanumerics(digits int) ([]string, []rune) {
	stringResult := []string{}
	asciiResult := []rune{}
	charset := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	for range digits {
		b := charset[rand.Intn(len(charset))]
		stringResult = append(stringResult, string(b))
		asciiResult = append(asciiResult, rune(b)-48)
	}

	return stringResult, asciiResult
}
