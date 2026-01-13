package storage

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/sirupsen/logrus"
)

type Storage struct {
	ctx    context.Context
	logger *logrus.Logger
	ext    *sqlx.DB
}

func New(ctx context.Context, logger *logrus.Logger, ext *sqlx.DB) *Storage {
	return &Storage{
		ctx:    ctx,
		logger: logger,
		ext:    ext,
	}
}
