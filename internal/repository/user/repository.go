package user

import (
	"api-api3-single/internal/model"
	"github.com/google/uuid"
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

func (r Repository) UpdateGenUser(userUUID uuid.UUID, updates map[string]interface{}) error {
	return r.db.Model(&GenUser{}).Where("uuid =?", userUUID).Updates(updates).Error
}

func (r Repository) GetVAppGenUserByUUID(uuid uuid.UUID) (VAppGenUser, error) {
	user := VAppGenUser{}
	return user, r.db.Where("uuid = ?", uuid).First(&user).Error
}

func (r Repository) GetByUUID(uuid string) (model.GenUser, error) {
	var user model.GenUser
	err := r.db.Where("uuid = ?", uuid).First(&user).Error
	return user, err
}

func (r Repository) Update(userUUID uuid.UUID, updates map[string]interface{}) error {
	return r.db.Model(&model.GenUser{}).Where("uuid =?", userUUID).Updates(updates).Error
}
