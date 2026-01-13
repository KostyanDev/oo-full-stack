package domain

type SeafoodItem struct {
	ID               string
	Name             string
	Species          string
	OriginCountry    string
	ProductionMethod string
	PricePerTonne    int
	SupplierName     string
	Certification    string
}

type UpdateSeafoodItem struct {
	ID string

	Name             *string
	Species          *string
	OriginCountry    *string
	ProductionMethod *string
	PricePerTonne    *int
	SupplierName     *string
	Certification    *string
}

type GetSeafoodItem struct {
	ID       *string
	MinPrice *int
	MaxPrice *int
}
