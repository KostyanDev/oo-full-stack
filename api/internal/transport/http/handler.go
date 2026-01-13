package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"oo-api/internal/service"
	"oo-api/internal/transport/converters"
)

// GetProducts
//
// @Summary Get products
// @Description Returns a list of products. If "id" query param is provided, returns 0 or 1 item.
// @Tags Products
// @Accept  json
// @Produce json
// @Param id query string false "Product ID"
// @Success 200 {array} converters.SeafoodResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /products [get]
func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	filter, err := converters.ParseGetSeafoodRequest(r.URL.Query())
	if err != nil {
		http.Error(w, "invalid query parameters", http.StatusBadRequest)
		return
	}

	items, err := h.service.Get(r.Context(), filter)
	if err != nil {
		h.log.WithError(err).Error("Error retrieving products")
		http.Error(w, "failed to retrieve products", http.StatusInternalServerError)
		return
	}

	resp := converters.ToRespSeafoods(items)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.log.WithError(err).Error("Failed to encode response")
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

// CreateProduct
//
// @Summary Create product
// @Description Creates a new product. For the challenge, client sets only name; other fields are dummy.
// @Tags Products
// @Accept  json
// @Produce json
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /products [post]
func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	// 1. Parse HTTP → transport request
	var req converters.CreateSeafoodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	item := converters.ToDomainCreateSeafood(req)
	if err := h.service.Create(r.Context(), item); err != nil {
		h.log.WithContext(r.Context()).
			WithError(err).
			Error("failed to create product")

		http.Error(w, "failed to create product", http.StatusInternalServerError)
		return
	}

	resp := converters.ToRespSeafood(item)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

// UpdateProduct
//
// @Summary Update product
// @Description Updates a product (for the challenge: update name).
// @Tags Products
// @Accept  json
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /products/{id} [patch]
func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := converters.ParseProductIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var req converters.UpdateSeafoodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	req.ID = id
	upd := converters.ToDomainUpdateSeafood(req)

	if err := h.service.Update(r.Context(), upd); err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidUpdate):
			http.Error(w, "invalid update", http.StatusBadRequest)
			return
		case errors.Is(err, service.ErrNotFound):
			http.Error(w, "not found", http.StatusNotFound)
			return
		default:
			h.log.WithContext(r.Context()).WithError(err).Error("error updating product")
			http.Error(w, "failed to update product", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// DeleteProduct
//
// @Summary Delete product
// @Description Deletes a product (soft delete).
// @Tags Products
// @Accept  json
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /products/{id} [delete]
func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := converters.ParseProductIDFromPath(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		h.log.WithContext(r.Context()).WithError(err).Error("error deleting product")
		http.Error(w, "failed to delete product", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
