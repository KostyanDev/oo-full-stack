package http

import (
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "oo-api/docs"
)

func RegisterRoutes(router *mux.Router, handler *Handler) {
	router.HandleFunc("/products", handler.GetProducts).Methods(http.MethodGet)
	router.HandleFunc("/products", handler.CreateProduct).Methods(http.MethodPost)

	router.HandleFunc("/products/{id}", handler.DeleteProduct).Methods(http.MethodDelete)
	router.HandleFunc("/products/{id}", handler.UpdateProduct).Methods(http.MethodPatch)

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
}
