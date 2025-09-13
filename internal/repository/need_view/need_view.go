package need_view

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewNeedView(db *gorm.DB) Repository {
	return Repository{db: db}
}
