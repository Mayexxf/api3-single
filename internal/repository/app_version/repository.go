package app_version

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

func (r Repository) FindAll() ([]DictAppVersion, error) {
	var result []DictAppVersion
	return result, r.db.Where("deleted_at IS NULL").Find(&result).Error
}
