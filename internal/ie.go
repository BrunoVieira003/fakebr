package internal

import (
	"fmt"
	"strings"
)

var UFs = []string{
	"AC",
	"AL",
	"AM",
	"AP",
	"BA",
	"CE",
	"DF",
	"ES",
	"GO",
	"MA",
	"MG",
	"MS",
	"MT",
	"PA",
	"PB",
	"PE",
	"PI",
	"PR",
	"RJ",
	"RN",
	"RO",
	"RR",
	"RS",
	"SC",
	"SE",
	"SP",
	"TO",
}

var geradoresIE = map[string]func() string{
	"AC": gerarIE_AC,
	"AL": gerarIE_AL,
	"AM": gerarIE_AM,
	"AP": gerarIE_AP,
	"BA": gerarIE_BA,
	"CE": gerarIE_CE,
	"DF": gerarIE_DF,
	"ES": gerarIE_ES,
	"GO": gerarIE_GO,
	"MA": gerarIE_MA,
	"MG": gerarIE_MG,
	"MS": gerarIE_MS,
	"MT": gerarIE_MT,
	"PA": gerarIE_PA,
	"PB": gerarIE_PB,
	"PE": gerarIE_PE,
	"PI": gerarIE_PI,
	"PR": gerarIE_PR,
	"RJ": gerarIE_RJ,
	"RN": gerarIE_RN,
	"RO": gerarIE_RO,
	"RR": gerarIE_RR,
	"RS": gerarIE_RS,
	"SC": gerarIE_SC,
	"SE": gerarIE_SE,
	"SP": gerarIE_SP,
	"TO": gerarIE_TO,
}

func UFSuportada(uf string) bool {
	_, ok := geradoresIE[strings.ToUpper(strings.TrimSpace(uf))]

	return ok
}

func GerarIE(uf string) string {
	gerador, ok := geradoresIE[strings.ToUpper(strings.TrimSpace(uf))]
	if !ok {
		return gerarIE_SP()
	}

	return gerador()
}

// baseComPrefixo monta uma base que começa com o prefixo fixo da UF e é
// completada com dígitos aleatórios.
func baseComPrefixo(prefixo string, aleatorios int) []int {
	base := SepararDigitos(prefixo)

	return append(base, RandomNumerics(aleatorios)...)
}

// dvMod11 calcula 11 menos o resto da divisão por 11, convertendo 10 e 11 em 0.
func dvMod11(soma int) int {
	dv := 11 - soma%11
	if dv > 9 {
		return 0
	}

	return dv
}

// dvMod11Subtraindo10 calcula 11 menos o resto da divisão por 11 e, quando o
// resultado passa de 9, subtrai 10 dele.
func dvMod11Subtraindo10(soma int) int {
	dv := 11 - soma%11
	if dv > 9 {
		dv -= 10
	}

	return dv
}

// dvMod11Multiplicando10 multiplica a soma por 10 antes de tirar o resto por 11,
// convertendo 10 em 0.
func dvMod11Multiplicando10(soma int) int {
	dv := (soma * 10) % 11
	if dv == 10 {
		return 0
	}

	return dv
}

// dvMod10 calcula 10 menos o resto da divisão por 10, convertendo 10 em 0.
func dvMod10(soma int) int {
	return (10 - soma%10) % 10
}

// Acre: 13 dígitos iniciados em 01, com dois dígitos verificadores.
func gerarIE_AC() string {
	base := baseComPrefixo("01", 9)

	base = append(base, dvMod11(SomaPesos(base, []int{4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})))
	base = append(base, dvMod11(SomaPesos(base, []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Alagoas: 9 dígitos iniciados em 24, com o terceiro dígito indicando o tipo
// de empresa (0, 3, 5, 7 ou 8).
func gerarIE_AL() string {
	tipo := RandomChoice([]int{0, 3, 5, 7, 8})
	base := baseComPrefixo(fmt.Sprintf("24%d", tipo), 5)

	base = append(base, dvMod11Multiplicando10(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Amazonas: 9 dígitos, com tratamento próprio quando a soma é menor que 11.
func gerarIE_AM() string {
	base := RandomNumerics(8)

	soma := SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})
	dv := 0
	if soma < 11 {
		dv = 11 - soma
	} else {
		dv = dvMod11(soma)
	}

	base = append(base, dv)

	return JuntarDigitos(base)
}

// Amapá: 9 dígitos iniciados em 03, com parcela e dígito de exceção definidos
// pela faixa em que a inscrição se encontra.
func gerarIE_AP() string {
	numero := RandomNumber(1, 999999)
	base := SepararDigitos(fmt.Sprintf("03%06d", numero))

	parcela, excecao := 0, 0
	switch {
	case numero <= 17000:
		parcela, excecao = 5, 0
	case numero <= 19022:
		parcela, excecao = 9, 1
	}

	soma := parcela + SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})
	dv := 11 - soma%11
	switch dv {
	case 10:
		dv = 0
	case 11:
		dv = excecao
	}

	base = append(base, dv)

	return JuntarDigitos(base)
}

// Bahia: 9 dígitos. O segundo dígito da inscrição define se o cálculo usa
// módulo 10 ou módulo 11, e o último verificador é calculado antes do
// penúltimo.
func gerarIE_BA() string {
	base := RandomNumerics(7)

	modulo11 := base[1] == 6 || base[1] == 7 || base[1] == 9
	dv := dvMod10
	if modulo11 {
		dv = dvMod11
	}

	ultimo := dv(SomaPesos(base, []int{8, 7, 6, 5, 4, 3, 2}))

	comUltimo := append(append([]int{}, base...), ultimo)
	penultimo := dv(SomaPesos(comUltimo, []int{9, 8, 7, 6, 5, 4, 3, 2}))

	base = append(base, penultimo, ultimo)

	return JuntarDigitos(base)
}

// Ceará: 9 dígitos.
func gerarIE_CE() string {
	base := RandomNumerics(8)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Distrito Federal: 13 dígitos iniciados em 07, com dois dígitos verificadores.
func gerarIE_DF() string {
	base := baseComPrefixo("07", 9)

	base = append(base, dvMod11(SomaPesos(base, []int{4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})))
	base = append(base, dvMod11(SomaPesos(base, []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Espírito Santo: 9 dígitos.
func gerarIE_ES() string {
	base := RandomNumerics(8)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Goiás: 9 dígitos iniciados em 10, 11 ou 15, com uma faixa de inscrições em
// que o resto 1 gera dígito 1.
func gerarIE_GO() string {
	prefixo := RandomChoice([]string{"10", "11", "15"})
	base := baseComPrefixo(prefixo, 6)

	numero := 0
	for _, d := range base {
		numero = numero*10 + d
	}

	soma := SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})
	resto := soma % 11

	dv := 0
	switch resto {
	case 0:
		dv = 0
	case 1:
		if numero >= 10103105 && numero <= 10119997 {
			dv = 1
		}
	default:
		dv = 11 - resto
	}

	base = append(base, dv)

	return JuntarDigitos(base)
}

// Maranhão: 9 dígitos iniciados em 12.
func gerarIE_MA() string {
	base := baseComPrefixo("12", 6)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Minas Gerais: 13 dígitos, sendo os três primeiros o código do município.
// O primeiro verificador usa um zero intercalado após o código do município e
// a soma dos algarismos dos produtos.
func gerarIE_MG() string {
	base := baseComPrefixo(fmt.Sprintf("%03d", RandomNumber(1, 853)), 8)

	comZero := append([]int{base[0], base[1], base[2], 0}, base[3:]...)
	soma := 0
	for i, d := range comZero {
		peso := 1
		if i%2 != 0 {
			peso = 2
		}

		produto := d * peso
		soma += produto/10 + produto%10
	}

	base = append(base, dvMod10(soma))
	base = append(base, dvMod11(SomaPesos(base, []int{3, 2, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Mato Grosso do Sul: 9 dígitos iniciados em 28.
func gerarIE_MS() string {
	base := baseComPrefixo("28", 6)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Mato Grosso: 11 dígitos.
func gerarIE_MT() string {
	base := RandomNumerics(10)

	base = append(base, dvMod11(SomaPesos(base, []int{3, 2, 9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Pará: 9 dígitos iniciados em 15.
func gerarIE_PA() string {
	base := baseComPrefixo("15", 6)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Paraíba: 9 dígitos.
func gerarIE_PB() string {
	base := RandomNumerics(8)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Pernambuco: 9 dígitos (formato atual), com dois dígitos verificadores.
func gerarIE_PE() string {
	base := RandomNumerics(7)

	base = append(base, dvMod11Subtraindo10(SomaPesos(base, []int{8, 7, 6, 5, 4, 3, 2})))
	base = append(base, dvMod11Subtraindo10(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Piauí: 9 dígitos.
func gerarIE_PI() string {
	base := RandomNumerics(8)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Paraná: 10 dígitos, com dois dígitos verificadores.
func gerarIE_PR() string {
	base := RandomNumerics(8)

	base = append(base, dvMod11(SomaPesos(base, []int{3, 2, 7, 6, 5, 4, 3, 2})))
	base = append(base, dvMod11(SomaPesos(base, []int{4, 3, 2, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Rio de Janeiro: 8 dígitos.
func gerarIE_RJ() string {
	base := RandomNumerics(7)

	base = append(base, dvMod11(SomaPesos(base, []int{2, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Rio Grande do Norte: 9 dígitos iniciados em 20.
func gerarIE_RN() string {
	base := baseComPrefixo("20", 6)

	base = append(base, dvMod11Multiplicando10(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Rondônia: 14 dígitos (formato vigente desde 2000), sendo os três primeiros o
// código do município.
func gerarIE_RO() string {
	base := baseComPrefixo(fmt.Sprintf("%03d", RandomNumber(1, 999)), 10)

	base = append(base, dvMod11Subtraindo10(SomaPesos(base, []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Roraima: 9 dígitos iniciados em 24, com dígito verificador em módulo 9.
func gerarIE_RR() string {
	base := baseComPrefixo("24", 6)

	soma := SomaPesos(base, []int{1, 2, 3, 4, 5, 6, 7, 8})
	base = append(base, soma%9)

	return JuntarDigitos(base)
}

// Rio Grande do Sul: 10 dígitos, sendo os três primeiros o código do município.
func gerarIE_RS() string {
	base := baseComPrefixo(fmt.Sprintf("%03d", RandomNumber(1, 467)), 6)

	base = append(base, dvMod11(SomaPesos(base, []int{2, 9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Santa Catarina: 9 dígitos.
func gerarIE_SC() string {
	base := RandomNumerics(8)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// Sergipe: 9 dígitos.
func gerarIE_SE() string {
	base := RandomNumerics(8)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}

// São Paulo: 12 dígitos, com os verificadores na 9ª e na 12ª posição.
func gerarIE_SP() string {
	base := RandomNumerics(8)

	dv1 := SomaPesos(base, []int{1, 3, 4, 5, 6, 7, 8, 10}) % 11 % 10
	base = append(base, dv1)

	base = append(base, RandomNumerics(2)...)

	dv2 := SomaPesos(base, []int{3, 2, 10, 9, 8, 7, 6, 5, 4, 3, 2}) % 11 % 10
	base = append(base, dv2)

	return JuntarDigitos(base)
}

// Tocantins: 11 dígitos, sendo o 3º e o 4º o tipo de empresa (01, 02, 03 ou
// 99). Esses dois dígitos não entram no cálculo do verificador.
func gerarIE_TO() string {
	tipo := RandomChoice([]string{"01", "02", "03", "99"})

	base := RandomNumerics(2)
	base = append(base, SepararDigitos(tipo)...)
	base = append(base, RandomNumerics(6)...)

	base = append(base, dvMod11(SomaPesos(base, []int{9, 8, 0, 0, 7, 6, 5, 4, 3, 2})))

	return JuntarDigitos(base)
}
