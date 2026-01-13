package dto

import "oo-api/internal/domain"

type SeafoodItemStorage struct {
	ID               string `db:"id"`
	Name             string `db:"name"`
	Species          string `db:"species"`
	OriginCountry    string `db:"origin_country"`
	ProductionMethod string `db:"production_method"`
	PricePerTonne    int    `db:"price_per_tonne"`
	SupplierName     string `db:"supplier_name"`
	Certification    string `db:"certification"`
	IsDeleted        bool   `db:"is_deleted"`
}

type SeafoodItemsStorage []SeafoodItemStorage

func (s SeafoodItemStorage) ToDomain() domain.SeafoodItem {
	return domain.SeafoodItem{
		ID:               s.ID,
		Name:             s.Name,
		Species:          s.Species,
		OriginCountry:    s.OriginCountry,
		ProductionMethod: s.ProductionMethod,
		PricePerTonne:    s.PricePerTonne,
		SupplierName:     s.SupplierName,
		Certification:    s.Certification,
	}
}

func (ss SeafoodItemsStorage) ToDomain() []domain.SeafoodItem {
	out := make([]domain.SeafoodItem, 0, len(ss))
	for _, it := range ss {
		out = append(out, it.ToDomain())
	}
	return out
}
