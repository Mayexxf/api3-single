package doc

import (
	"api-api3-single/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VAppUser struct {
	db *gorm.DB
}

func NewVAppUser(db *gorm.DB) *VAppUser {
	return &VAppUser{db: db}
}

func (r *VAppUser) GetByUUID(uuid uuid.UUID) (*model.VappGenUser, error) {
	user := &model.VappGenUser{}
	return user, r.db.Where("uuid = ?", uuid).First(user).Error
}
