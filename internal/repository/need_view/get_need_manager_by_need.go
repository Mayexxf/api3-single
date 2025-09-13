package need_view

import (
	"api-api3-single/internal/dto"
	"fmt"
)

func (r Repository) GetNeedManagerByNeed(needUUID string) ([]dto.AppNeedViewManager, error) {
	if r.db == nil {
		return nil, fmt.Errorf("need_view repo is not initialized: db is nil")
	}

	var managers []dto.AppNeedViewManager

	q := `SELECT need_manager.uuid, need_manager.name, need_manager.phone, need_manager.icon, gen_user.icon_uuid FROM need_manager_by_need
			  JOIN need_manager ON need_manager.uuid = need_manager_by_need.manager_uuid
        	  JOIN gen_user ON need_manager.uuid = gen_user.uuid
			  WHERE need_manager.status = B'1' 
			  AND need_manager.deleted_at IS NULL 
			  AND need_manager_by_need.deleted_at IS NULL 
			  AND need_manager_by_need.need_uuid = ?`

	result := r.db.Raw(q, needUUID).Scan(&managers)
	if result.Error != nil {
		return nil, result.Error
	}

	return managers, nil
}
