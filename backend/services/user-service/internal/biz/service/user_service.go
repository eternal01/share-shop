package service

type UserDomainService struct{}

func NewUserDomainService() *UserDomainService {
	return &UserDomainService{}
}

func (s *UserDomainService) NormalizeReferralPath(path string) string {
	if path == "" {
		return "root"
	}
	return path
}
