package handler

import (
	"fmt"
	"github.com/tekluabayneh/ccvalidator/pkg/validator"
	"net/http"
)

type Validator struct{}

func (v *Validator) IsValid(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	result := validator.Validate("378282246310005")
	fmt.Printf("validate card %s and %t\n", result.CardType, result.IsValid)

}
