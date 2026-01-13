package converters

import (
	"errors"
	"net/http"
	"oo-api/internal/domain"

	"github.com/gorilla/mux"
)

type UpdateSeafoodRequest struct {
	ID               string  `json:"id"`
	Name             *string `json:"name"`
	Species          *string `json:"species"`
	OriginCountry    *string `json:"origin_country"`
	ProductionMethod *string `json:"production_method"`
	PricePerTonne    *int    `json:"price_per_tonne"`
	SupplierName     *string `json:"supplier_name"`
	Certification    *string `json:"certification"`
}

func ToDomainUpdateSeafood(req UpdateSeafoodRequest) domain.UpdateSeafoodItem {
	retVal := domain.UpdateSeafoodItem{
		ID: req.ID,
	}

	if req.Name != nil {
		retVal.Name = req.Name
	}
	if req.Species != nil {
		retVal.Species = req.Species
	}
	if req.OriginCountry != nil {
		retVal.OriginCountry = req.OriginCountry
	}
	if req.ProductionMethod != nil {
		retVal.ProductionMethod = req.ProductionMethod
	}
	if req.PricePerTonne != nil {
		retVal.PricePerTonne = req.PricePerTonne
	}
	if req.SupplierName != nil {
		retVal.SupplierName = req.SupplierName
	}
	if req.Certification != nil {
		retVal.Certification = req.Certification
	}

	return retVal
}

var ErrInvalidID = errors.New("invalid id")

func ParseProductIDFromPath(r *http.Request) (string, error) {
	id := mux.Vars(r)["id"]
	if id == "" {
		return "", ErrInvalidID
	}
	return id, nil
}
