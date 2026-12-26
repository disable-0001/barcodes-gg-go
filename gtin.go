package barcodesgg

import "strings"

// CheckDigit returns the check digit for a UPC, EAN or GTIN without its last digit.
// It returns -1 when the text is empty or holds a character that is not a digit.
func CheckDigit(digits string) int {
	if digits == "" {
		return -1
	}
	sum := 0
	for i := 0; i < len(digits); i++ {
		d := int(digits[len(digits)-1-i]) - '0'
		if d < 0 || d > 9 {
			return -1
		}
		if i%2 == 0 {
			d *= 3
		}
		sum += d
	}
	return (10 - sum%10) % 10
}

// ValidGTIN reports whether a code has 8, 12, 13 or 14 digits and a correct check digit.
// A valid check digit does not prove that a product exists.
func ValidGTIN(code string) bool {
	switch len(code) {
	case 8, 12, 13, 14:
		return CheckDigit(code[:len(code)-1]) == int(code[len(code)-1])-'0'
	}
	return false
}

// GTIN14 puts zeros in front of a valid code until it has 14 digits. A UPC with 12 digits and
// the same code as an EAN with 13 digits give the same result, so it is a good database key.
// It returns an empty string when the code is not valid.
func GTIN14(code string) string {
	if !ValidGTIN(code) {
		return ""
	}
	return strings.Repeat("0", 14-len(code)) + code
}
