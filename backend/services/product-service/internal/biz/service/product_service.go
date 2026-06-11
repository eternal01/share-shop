package service

type ProductDomainService struct{}

func NewProductDomainService() *ProductDomainService {
	return &ProductDomainService{}
}

func (s *ProductDomainService) IsAvailable(status string) bool {
	return status == "active"
}
