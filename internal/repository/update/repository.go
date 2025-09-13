package update

import (
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Repository struct {
	logger *zap.Logger
	db     *gorm.DB
}

func New(logger *zap.Logger, db *gorm.DB) Repository {
	return Repository{logger: logger, db: db}
}
