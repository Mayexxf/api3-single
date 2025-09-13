package user

import (
	"api-api3-single/internal/repository/app_version"
	"api-api3-single/internal/repository/user"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type (
	Repository interface {
		UpdateGenUser(userUUID uuid.UUID, updates map[string]interface{}) error
		GetVAppGenUserByUUID(uuid uuid.UUID) (user.VAppGenUser, error)
	}
	DictAppVersionRepository interface {
		FindAll() ([]app_version.DictAppVersion, error)
	}
)

type Service struct {
	logger                   *zap.Logger
	repository               Repository
	dictAppVersionRepository DictAppVersionRepository
}

func New(logger *zap.Logger, repository Repository, dictAppVersionRepository DictAppVersionRepository) Service {
	return Service{logger: logger, repository: repository, dictAppVersionRepository: dictAppVersionRepository}
}

func (r Service) UpdateAppInfo(
	userUUID uuid.UUID,
	pushID *string,
	os string,
	appVersion float64,
) (user.VAppGenUser, []app_version.DictAppVersion, error) {
	updates := map[string]interface{}{}
	if pushID != nil {
		updates["push_id"] = pushID
	}
	updates["app_os"] = &os
	updates["app_version"] = &appVersion
	updates["updated_at_app"] = time.Now().Unix()
	if err := r.repository.UpdateGenUser(userUUID, updates); err != nil {
		return user.VAppGenUser{}, nil, err
	}

	vAppUser, err := r.repository.GetVAppGenUserByUUID(userUUID)
	if err != nil {
		return user.VAppGenUser{}, nil, err
	}

	appVersions, err := r.dictAppVersionRepository.FindAll()
	if err != nil {
		return user.VAppGenUser{}, nil, err
	}
	return vAppUser, appVersions, nil
}
