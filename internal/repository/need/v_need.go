package need

import (
	"api-api3-single/internal/dto"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewVNeed(db *gorm.DB) Repository { return Repository{db: db} }

func (r Repository) GetNeedInfo(uuid string, holdingUUID string) (dto.NeedInfo, error) {
	var result dto.NeedInfo

	q := `SELECT uuid, only_authorized, holding_uuid, holding_name, organisation_uuid, organisation_name, counterparty_uuid, counterparty_name, contract_uuid, contract_name, transportation_type_uuid, transportation_type_name, number, date, from_uuid, from_name_work, to_uuid, to_name_work, distance, flight_duration, nomenclature_uuid, nomenclature_name, nomenclature_unit_uuid, nomenclature_unit_name, volume_plan, date_begin, date_end, vehicle_count, volume_one_car, price_customer, price_carrier, service_customer_uuid, service_customer_name, service_carrier_uuid, service_carrier_name, platon, prepayment, method_loading, method_unloading, comment, vehicle_comment, vehicle_restrictions, downtime, private as private_need, only_like, without_trailer, over_one_car, status_uuid, status_name, factor, comment_need, cargo_cost, cargo_okei_uuid, cargo_okei_name, shortage_limit, shortage_okei_name, shortage_okei_uuid, charter
		  FROM v_need
		  WHERE uuid = ? AND holding_uuid = ?
          LIMIT 1`

	if err := r.db.Raw(q, uuid, holdingUUID).Scan(&result).Error; err != nil {
		return result, err
	}
	return result, nil
}

func (r Repository) GetNeedCounterpartyPrivate(needUUID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	q := `SELECT counterparty_uuid, name as counterparty_name
		  FROM v_need_counterparty_by_need
		  WHERE need_uuid = ?`

	if err := r.db.Raw(q, needUUID).Scan(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}
