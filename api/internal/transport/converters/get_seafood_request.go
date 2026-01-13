package converters

import (
	"net/url"
	"strconv"

	"oo-api/internal/domain"
)

func ParseGetSeafoodRequest(query url.Values) (domain.GetSeafoodItem, error) {
	var request domain.GetSeafoodItem

	if idStr := query.Get("id"); idStr != "" {
		request.ID = &idStr
	}

	if v := query.Get("min_price"); v != "" {
		min, err := strconv.Atoi(v)
		if err != nil {
			return request, err
		}
		request.MinPrice = &min
	}

	if v := query.Get("max_price"); v != "" {
		max, err := strconv.Atoi(v)
		if err != nil {
			return request, err
		}
		request.MaxPrice = &max
	}

	return request, nil
}
