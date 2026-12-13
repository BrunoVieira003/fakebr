package internal

import (
	"math/rand"
	"strconv"
	"strings"
)

type CNPJConfig struct {
	Legacy bool
}

func GerarCNPJ(config CNPJConfig) string {
	if config.Legacy {
		return gerarCNPJLegado()
	}

	return gerarCNPJAlfanumerico()
}

func gerarCNPJLegado() string {
	base := []int{}
	for range 12 {
		base = append(base, rand.Intn(10))
	}

	pesos := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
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

	pesos = []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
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

func gerarCNPJAlfanumerico() string {
	base := []string{}
	baseAscii := []rune{}
	charset := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for range 12 {
		b := charset[rand.Intn(len(charset))]
		base = append(base, string(b))
		baseAscii = append(baseAscii, rune(b)-48)
	}

	soma := 0
	pesos := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	for i, v := range baseAscii {
		soma += int(v) * pesos[i]
	}
	resto := soma % 11
	dv1 := 0
	if resto >= 2 {
		dv1 = 11 - resto
	}

	base = append(base, strconv.Itoa(dv1))
	baseAscii = append(baseAscii, rune(dv1))

	soma = 0
	pesos = []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	for i, v := range baseAscii {
		soma += int(v) * pesos[i]
	}
	resto = soma % 11
	dv2 := 0
	if resto >= 2 {
		dv2 = 11 - resto
	}

	base = append(base, strconv.Itoa(dv2))

	return strings.Join(base, "")
}
