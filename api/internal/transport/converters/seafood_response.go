package converters

import "oo-api/internal/domain"

type SeafoodResponse struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Species          string `json:"species"`
	OriginCountry    string `json:"origin_country"`
	ProductionMethod string `json:"production_method"`
	PricePerTonne    int    `json:"price_per_tonne"`
	SupplierName     string `json:"supplier_name"`
	Certification    string `json:"certification"`
}

func ToRespSeafood(resp domain.SeafoodItem) SeafoodResponse {
	return SeafoodResponse{
		ID:               resp.ID,
		Name:             resp.Name,
		Species:          resp.Species,
		OriginCountry:    resp.OriginCountry,
		ProductionMethod: resp.ProductionMethod,
		PricePerTonne:    resp.PricePerTonne,
		SupplierName:     resp.SupplierName,
		Certification:    resp.Certification,
	}
}

func ToRespSeafoods(resp []domain.SeafoodItem) []SeafoodResponse {
	retVal := make([]SeafoodResponse, len(resp))
	for i, val := range resp {
		retVal[i] = ToRespSeafood(val)
	}
	return retVal
}
