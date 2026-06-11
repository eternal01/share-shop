package service

type OrderDomainService struct{}

func NewOrderDomainService() *OrderDomainService {
	return &OrderDomainService{}
}

func (s *OrderDomainService) CanCancel(status string) bool {
	return status == "created" || status == "paid"
}
