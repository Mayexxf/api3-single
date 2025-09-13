package need_view

import "api-api3-single/internal/dto"

func (r Repository) GetNeed(needUUID string) (dto.AppNeedViewNeed, error) {
	var need dto.AppNeedViewNeed

	q := `SELECT need.only_like, need.without_trailer, need_route.polyline 
			FROM need
			JOIN need_route ON need_route.uuid = need.route_uuid 
         	WHERE need.uuid = ? 
         	LIMIT 1`

	result := r.db.Raw(q, needUUID).Scan(&need)
	if result.Error != nil {
		return need, result.Error
	}

	return need, nil
}
