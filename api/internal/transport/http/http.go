package http

import (
	"context"

	"oo-api/internal/domain"
	"oo-api/internal/service"

	"github.com/sirupsen/logrus"
)

type Service interface {
	Create(ctx context.Context, item domain.SeafoodItem) error
	Get(ctx context.Context, filter domain.GetSeafoodItem) ([]domain.SeafoodItem, error)
	Update(ctx context.Context, upd domain.UpdateSeafoodItem) error
	Delete(ctx context.Context, id string) error
}

type Handler struct {
	ctx     context.Context
	log     *logrus.Logger
	service Service
}

func New(ctx context.Context, log *logrus.Logger, svc *service.Service) *Handler {
	return &Handler{
		ctx:     ctx,
		log:     log,
		service: svc,
	}
}
