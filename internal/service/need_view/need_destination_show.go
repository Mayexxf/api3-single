package need_view

import (
	"api-api3-single/internal/model"

	"github.com/google/uuid"
)

func (r Service) NeedDestinationShow(needDestinationUUID uuid.UUID) (*model.NeedDestination, error) {
	return r.needDestinationRepo.FindByUUID(needDestinationUUID)
}
