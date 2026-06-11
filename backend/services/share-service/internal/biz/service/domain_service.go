package service

import (
	"errors"

	"share-shop/services/share-service/internal/biz/entity"
)

type ShareValidator struct{}

func NewShareValidator() *ShareValidator {
	return &ShareValidator{}
}

func (v *ShareValidator) ValidateShareRecord(record *entity.ShareRecord) error {
	if record == nil || record.ShareUserID == 0 {
		return errors.New("invalid share record")
	}
	return nil
}
