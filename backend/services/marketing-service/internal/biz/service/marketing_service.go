package service

type MarketingDomainService struct{}

func NewMarketingDomainService() *MarketingDomainService {
	return &MarketingDomainService{}
}

func (s *MarketingDomainService) ShouldRecommend(score int) bool {
	return score >= 70
}
