package internal

import (
	"math/rand"
	"strconv"
	"strings"
)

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

func RandomNumber(min, max int) int {
	return min + rand.Intn(max-min+1)
}

func RandomChoice[T any](options []T) T {
	return options[rand.Intn(len(options))]
}

func JuntarDigitos(digitos []int) string {
	var sb strings.Builder
	for _, d := range digitos {
		sb.WriteString(strconv.Itoa(d))
	}

	return sb.String()
}

func SepararDigitos(numero string) []int {
	digitos := make([]int, 0, len(numero))
	for _, c := range numero {
		digitos = append(digitos, int(c-'0'))
	}

	return digitos
}

func SomaPesos(digitos []int, pesos []int) int {
	soma := 0
	for i, p := range pesos {
		soma += digitos[i] * p
	}

	return soma
}
