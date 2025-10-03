package validator

import (
	"strings"
	"unicode"
)

type ReturnType struct {
	CardType string
	IsValid  bool
}

func Validate(cardNumber string) *ReturnType {
	isCardValid := false
	cardType := ""

	if len(cardNumber) < 13 || len(cardNumber) > 19 {
		return &ReturnType{
			IsValid:  false,
			CardType: "Unknown",
		}
	}

	for _, v := range cardNumber {
		if !unicode.IsDigit(v) {
			isCardValid = false
			break
		}
		isCardValid = true
	}

	switch {
	case strings.HasPrefix(cardNumber, "4"):
		cardType = "visa"
	case strings.HasPrefix(cardNumber, "34") || strings.HasPrefix(cardNumber, "37"):
		cardType = "American Express"
	case strings.HasPrefix(cardNumber, "51") || strings.HasPrefix(cardNumber, "52") ||
		strings.HasPrefix(cardNumber, "53") || strings.HasPrefix(cardNumber, "54") ||
		strings.HasPrefix(cardNumber, "55"):
		cardType = "MasterCard"
	default:
		cardType = "Unknown"

	}

	return &ReturnType{
		CardType: cardType,
		IsValid:  isCardValid,
	}
}
