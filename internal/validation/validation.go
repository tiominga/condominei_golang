package validation

import "strings"



func NumbersJust(value string) string {
	var numbers strings.Builder

	for _, caractere := range value {
		if caractere >= '0' && caractere <= '9' {
			numbers.WriteRune(caractere)
		}
	}

	return numbers.String()
}

func IsValidCNPJ(cnpj string) bool {

	if len(cnpj) != 14 {
		return false
	}

	calcular := func(digitos string, pesos []int) int {
		soma := 0

		for i, peso := range pesos {
			soma += int(digitos[i]-'0') * peso
		}

		resto := soma % 11

		if resto < 2 {
			return 0
		}

		return 11 - resto
	}

	pesos1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	pesos2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}

	digito1 := calcular(cnpj[:12], pesos1)
	digito2 := calcular(cnpj[:13], pesos2)

	return int(cnpj[12]-'0') == digito1 &&
		int(cnpj[13]-'0') == digito2
} 