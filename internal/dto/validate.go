package dto

import (
	"regexp"
	"strconv"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New()

func init() {
	Validate.RegisterValidation("cpf", func(fl validator.FieldLevel) bool {
		cpf := regexp.MustCompile(`\D`).ReplaceAllString(fl.Field().String(), "") // keep only digits

		return ValidateCPF(cpf)
	})
}

func ValidateCPF(cpf string) bool {
	// Remove any non-digit characters
	re := regexp.MustCompile(`\D`)
	cpf = re.ReplaceAllString(cpf, "")

	if len(cpf) != 11 {
		return false
	}

	// Reject CPFs with all digits equal (e.g., 00000000000)
	allEqual := true
	for i := 1; i < len(cpf); i++ {
		if cpf[i] != cpf[0] {
			allEqual = false
			break
		}
	}
	if allEqual {
		return false
	}

	// Validate first check digit
	sum := 0
	for i := 0; i < 9; i++ {
		n, _ := strconv.Atoi(string(cpf[i]))
		sum += n * (10 - i)
	}
	firstCheck := (sum * 10) % 11
	if firstCheck == 10 {
		firstCheck = 0
	}
	if firstCheck != int(cpf[9]-'0') {
		return false
	}

	// Validate second check digit
	sum = 0
	for i := 0; i < 10; i++ {
		n, _ := strconv.Atoi(string(cpf[i]))
		sum += n * (11 - i)
	}
	secondCheck := (sum * 10) % 11
	if secondCheck == 10 {
		secondCheck = 0
	}
	if secondCheck != int(cpf[10]-'0') {
		return false
	}

	return true
}
