package service

import (
	"context"

	log "github.com/sirupsen/logrus"
	"oo-api/internal/domain"
)

func (s *Service) Create(ctx context.Context, item domain.SeafoodItem) error {
	if err := s.storage.CreateSeafoodItem(ctx, item); err != nil {
		log.WithContext(ctx).WithError(err).Error("failed to create seafood item")
		return err
	}
	return nil
}

func (s *Service) Get(ctx context.Context, filter domain.GetSeafoodItem) ([]domain.SeafoodItem, error) {
	items, err := s.storage.GetSeafoodItems(ctx, filter)
	if err != nil {
		log.WithContext(ctx).WithError(err).Error("failed to get seafood items")
		return nil, err
	}
	return items, nil
}

func (s *Service) Update(ctx context.Context, upd domain.UpdateSeafoodItem) error {

	exists, err := s.storage.SeafoodItemExists(ctx, upd.ID)
	if err != nil {
		log.WithContext(ctx).WithError(err).Error("failed to check seafood item existence")
		return err
	}
	if !exists {
		log.WithContext(ctx).Error("seafood item not found")
		return ErrNotFound
	}

	if err := s.storage.UpdateSeafoodItem(ctx, upd); err != nil {
		log.WithContext(ctx).WithError(err).Error("failed to update seafood item")
		return err
	}

	return nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	exists, err := s.storage.SeafoodItemExists(ctx, id)
	if err != nil {
		log.WithContext(ctx).WithError(err).Error("failed to check seafood item existence")
		return err
	}
	if !exists {
		log.WithContext(ctx).Error("seafood item not found")
		return ErrNotFound
	}

	if err := s.storage.DeleteSeafoodItem(ctx, id); err != nil {
		log.WithContext(ctx).WithError(err).Error("failed to delete seafood item")
		return err
	}

	return nil
}
