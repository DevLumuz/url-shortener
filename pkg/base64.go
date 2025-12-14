package pkg

var base62Chars = []rune(
	"0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz",
)

func ToBase62(number int64) string {
	if number == 0 {
		return "0"
	}
	var numberOnbase62 string
	for number != 0 {
		numberOnbase62 = string(base62Chars[number%62]) + numberOnbase62
		number = number / 62
	}
	return numberOnbase62
}

func FromBase62(base62String string) int64 {
	var number int64 = 0
	var power int64 = 1

	for i := len(base62String) - 1; i >= 0; i-- {
		char := rune(base62String[i])
		var value int64

		// Encontrar el valor del carácter
		for j, c := range base62Chars {
			if c == char {
				value = int64(j)
				break
			}
		}

		number += value * power
		power *= 62
	}

	return number
}
