package service

import "errors"

type UserValidator struct{}

func NewUserValidator() *UserValidator {
	return &UserValidator{}
}

func (v *UserValidator) ValidateUser(userID int64) error {
	if userID == 0 {
		return errors.New("invalid user id")
	}
	return nil
}
