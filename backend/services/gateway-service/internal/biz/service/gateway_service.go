package service

type GatewayDomainService struct{}

func NewGatewayDomainService() *GatewayDomainService {
	return &GatewayDomainService{}
}

func (s *GatewayDomainService) IsEnabled(routeTarget string) bool {
	return routeTarget != ""
}
