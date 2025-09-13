package need

import (
	"api-api3-single/internal/delivery/handler/app/need"
	"api-api3-single/internal/dto"
	"api-api3-single/internal/model"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type RepositoryVNeed interface {
	GetNeedInfo(uuid string, holdingUUID string) (dto.NeedInfo, error)
	GetNeedCounterpartyPrivate(needUUID string) ([]map[string]interface{}, error)
}

type RepositoryVNeedRouteSheet interface {
	GetNeedRouteSheetAll(uuid uuid.UUID) (model.VNeedRouteSheetAll, error)
	GetRouteSheetInfo(post need.GetNeedInfoRequest) ([]map[string]interface{}, error)
}

type Service struct {
	logger              *zap.Logger
	vNeedRepo           RepositoryVNeed
	vNeedRouteSheetRepo RepositoryVNeedRouteSheet
}

func NewService(logger *zap.Logger, vNeedRepo RepositoryVNeed, vNeedRouteSheetRepo RepositoryVNeedRouteSheet) Service {
	return Service{
		logger:              logger,
		vNeedRepo:           vNeedRepo,
		vNeedRouteSheetRepo: vNeedRouteSheetRepo,
	}
}
