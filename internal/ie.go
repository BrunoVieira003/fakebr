package internal

import (
	"math/rand"
	"strconv"
	"strings"
)

func GerarIE(uf string) string{
	switch(uf){
	case "SP": return gerarIE_SP()
	default: return gerarIE_SP()
	}
}

func gerarIE_SP() string {
	base := []int{}
	for range 8 {
		base = append(base, rand.Intn(10))
	}

	pesos := []int{1, 3, 4, 5, 6, 7, 8, 10}
	soma := 0
	for i, n := range pesos {
		soma += base[i] * n
	}
	
	
	dv1 := (soma % 11) % 10
	base = append(base, dv1)

	for range 2 {
		base = append(base, rand.Intn(10))
	}
	
	pesos = []int{3, 2, 10, 9, 8, 7, 6, 5, 4, 3, 2}
	soma = 0
	for i, n := range pesos {
		soma += base[i] * n
	}

	dv2 := (soma % 11) % 10
	base = append(base, dv2)

	baseConvertida := make([]string, len(base))
	for i, v := range base {
		baseConvertida[i] = strconv.Itoa(v)
	}

	return strings.Join(baseConvertida, "")
}
