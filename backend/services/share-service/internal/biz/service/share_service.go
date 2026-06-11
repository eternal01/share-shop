package service

import (
	"fmt"
	"time"
)

type ShareDomainService struct{}

func NewShareDomainService() *ShareDomainService {
	return &ShareDomainService{}
}

func (s *ShareDomainService) GenerateShareToken(userID int64) string {
	return fmt.Sprintf("share-%d-%d", userID, time.Now().UnixNano())
}
