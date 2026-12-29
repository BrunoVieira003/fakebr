package internal

import (
	"strconv"
	"strings"
)

type CNPJConfig struct {
	Alpha bool
}

func GerarCNPJ(config CNPJConfig) string {
	if config.Alpha {
		return gerarCNPJAlfanumerico()
	}
	
	return gerarCNPJNumerico()
}

func gerarCNPJNumerico() string {
	base := RandomNumerics(12)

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
	base, baseAscii := RandomAlphanumerics(12)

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
