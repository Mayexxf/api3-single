package need_view

import (
	"api-api3-single/internal/dto"
	"api-api3-single/internal/model"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type (
	DestinationRepository interface {
		FindByUUID(uuid uuid.UUID) (*model.NeedDestination, error)
	}

	RepoNeedView interface {
		GetNeedManagerByNeed(needUUID string) ([]dto.AppNeedViewManager, error)
		GetNeed(needUUID string) (dto.AppNeedViewNeed, error)
		GetVNeed(needUUID string) (dto.AppNeedViewVNeed, error)
	}
)

type Service struct {
	logger              *zap.Logger
	viewNeedRepo        RepoNeedView
	needDestinationRepo DestinationRepository
}

func NewService(
	logger *zap.Logger,
	viewNeedRepo RepoNeedView,
	needDestinationRepo DestinationRepository,
) Service {
	return Service{
		logger:              logger,
		viewNeedRepo:        viewNeedRepo,
		needDestinationRepo: needDestinationRepo,
	}
}
