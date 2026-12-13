package internal

import (
	"math/rand"
	"strconv"
	"strings"
)

func GerarCPF() string {
	base := []int{}
	for range 9 {
		base = append(base, rand.Intn(10))
	}

	pesos := []int{10, 9, 8, 7, 6, 5, 4, 3, 2}
	soma := 0
	for i, n := range pesos {
		soma += base[i] * n
	}

	resto := soma % 11
	dv1 := 0
	if resto >= 2 {
		dv1 = 11 - resto
	}

	base = append(base, dv1)

	pesos = []int{11, 10, 9, 8, 7, 6, 5, 4, 3, 2}
	soma = 0
	for i, n := range pesos {
		soma += base[i] * n
	}

	resto = soma % 11
	dv2 := 0
	if resto >= 2 {
		dv2 = 11 - resto
	}

	base = append(base, dv2)
	baseConvertida := make([]string, len(base))
	for i, v := range base {
		baseConvertida[i] = strconv.Itoa(v)
	}

	return strings.Join(baseConvertida, "")
}