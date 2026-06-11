package service

import (
	"fmt"
	"time"
)

type AuthDomainService struct{}

func NewAuthDomainService() *AuthDomainService {
	return &AuthDomainService{}
}

func (s *AuthDomainService) GenerateToken(userID int64) string {
	return fmt.Sprintf("auth-%d-%d", userID, time.Now().UnixNano())
}
