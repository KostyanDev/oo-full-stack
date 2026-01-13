package converters

import "oo-api/internal/domain"

type CreateSeafoodRequest struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Species          string `json:"species"`
	OriginCountry    string `json:"origin_country"`
	ProductionMethod string `json:"production_method"`
	PricePerTonne    int    `json:"price_per_tonne"`
	SupplierName     string `json:"supplier_name"`
	Certification    string `json:"certification"`
}

func ToDomainCreateSeafood(req CreateSeafoodRequest) domain.SeafoodItem {
	return domain.SeafoodItem{
		ID:               req.ID,
		Name:             req.Name,
		Species:          req.Species,
		OriginCountry:    req.OriginCountry,
		ProductionMethod: req.ProductionMethod,
		PricePerTonne:    req.PricePerTonne,
		SupplierName:     req.SupplierName,
		Certification:    req.Certification,
	}
}
