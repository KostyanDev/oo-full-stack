package service

import (
	"context"

	"oo-api/internal/domain"

	"github.com/sirupsen/logrus"
)

//go:generate go run go.uber.org/mock/mockgen@latest -source=service.go -destination=../../integration-tests/mocks/mock_storage.go -package=mocks
type Storage interface {
	CreateSeafoodItem(ctx context.Context, item domain.SeafoodItem) error
	GetSeafoodItems(ctx context.Context, filter domain.GetSeafoodItem) ([]domain.SeafoodItem, error)
	UpdateSeafoodItem(ctx context.Context, upd domain.UpdateSeafoodItem) error
	DeleteSeafoodItem(ctx context.Context, id string) error
	SeafoodItemExists(ctx context.Context, id string) (bool, error)
}

type Service struct {
	ctx     context.Context
	log     *logrus.Logger
	storage Storage
}

func New(ctx context.Context, log *logrus.Logger, storage Storage) *Service {
	return &Service{
		ctx:     ctx,
		log:     log,
		storage: storage,
	}
}
