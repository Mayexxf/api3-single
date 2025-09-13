package need_view

import "api-api3-single/internal/dto"

func (r Repository) GetVNeed(needUUID string) (dto.AppNeedViewVNeed, error) {
	var vNeed dto.AppNeedViewVNeed

	q := `SELECT organisation_name, counterparty_name, holding_name, date_begin, date_end, volume_plan, vehicle_count, 
       			 from_address, from_company, to_address, to_company, nomenclature_name, comment, vehicle_comment,
       			 vehicle_restrictions, shortage_limit, shortage_okei_name, cargo_cost, method_loading, method_unloading,
       			 prepayment, downtime
			FROM v_need 
         	WHERE uuid = ?`

	result := r.db.Raw(q, needUUID).Scan(&vNeed)
	if result.Error != nil {
		return vNeed, result.Error
	}

	return vNeed, nil
}
