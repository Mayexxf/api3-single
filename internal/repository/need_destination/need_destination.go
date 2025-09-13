package need_destination

import (
	"api-api3-single/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewNeedDestination(db *gorm.DB) Repository {
	return Repository{db: db}
}

func (r Repository) FindByUUID(uuid uuid.UUID) (*model.NeedDestination, error) {
	needDestination := &model.NeedDestination{}
	return needDestination, r.db.Where("uuid = ?", uuid).Find(needDestination).Error
}
