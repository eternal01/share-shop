package service

import "errors"

type AuthValidator struct{}

func NewAuthValidator() *AuthValidator {
	return &AuthValidator{}
}

func (v *AuthValidator) ValidateLoginCode(code string) error {
	if code == "" {
		return errors.New("login code cannot be empty")
	}
	return nil
}
