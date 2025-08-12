package validation

import (
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

var PhoneNumberValidator validator.Func = func(fl validator.FieldLevel) bool {
	if phoneNumber, ok := fl.Field().Interface().(string); ok {
		match, err := regexp.MatchString(`^0\d{9}$`, phoneNumber)
		if err != nil || !match {
			return false
		}
	}
	return true
}

var PasswordValidator validator.Func = func(fl validator.FieldLevel) bool {
	password, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}

	// Step 1: Check allowed characters + length
	baseRegex := regexp.MustCompile(`^[A-Za-z\d!@#$%^&*()_\-+=\[\]{}|\\;:'",.<>/?]{8,15}$`)
	if !baseRegex.MatchString(password) {
		return false
	}

	// Step 2: Check individual character group requirements
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`\d`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[@$!%*#?&]`).MatchString(password)

	return hasLower && hasUpper && hasDigit && hasSpecial
}

var UsernameValidator validator.Func = func(fl validator.FieldLevel) bool {
	if username, ok := fl.Field().Interface().(string); ok {
		match, err := regexp.MatchString(`^[a-z0-9]{5,20}$`, username)
		if err != nil || !match {
			return false
		}
	}
	return true
}

var FullNameValidator validator.Func = func(fl validator.FieldLevel) bool {
	if fullName, ok := fl.Field().Interface().(string); ok {
		// First check if the string matches the pattern (letters and spaces only)
		match, err := regexp.MatchString(`^[A-Za-z ]+$`, fullName)
		if err != nil || !match {
			return false
		}

		// Then check the length requirements
		trimmed := strings.TrimSpace(fullName)
		if len(trimmed) < 5 || len(trimmed) > 50 {
			return false
		}

		return true
	}
	return false
}
