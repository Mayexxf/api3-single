package need

import (
	"api-api3-single/internal/dto"
)

func (r Service) GetNeedInfo(uuid string, holdingUUID string) (dto.NeedInfo, error) {
	return r.vNeedRepo.GetNeedInfo(uuid, holdingUUID)
}
