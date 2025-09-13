package counterparty

import (
	"api-api3-single/internal/dto"

	"gorm.io/gorm"
)

type Counterparty struct {
	db *gorm.DB
}

func New(db *gorm.DB) Counterparty {
	return Counterparty{db: db}
}

func (r Counterparty) GetAppCustomer(data dto.SearchCustomerFromActRequest, holdingUUID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("dict_counterparty").
		Select(`
            dict_counterparty.uuid,
            dict_counterparty.name,
            dict_counterparty.address_city AS info1,
            dict_counterparty.phone AS info2
        `).
		Joins("JOIN gen_client_by_holding ON gen_client_by_holding.counterparty_uuid = dict_counterparty.uuid").
		Where("gen_client_by_holding.holding_uuid = ?", holdingUUID).
		Where("gen_client_by_holding.is_customer = ?", 1).
		Where("dict_counterparty.deleted_at IS NULL").
		Order("dict_counterparty.name").
		Offset(data.Page * data.PerPage).
		Limit(data.PerPage)

	if data.Search != "" {
		query = query.Where("dict_counterparty.name ILIKE ? OR dict_counterparty.name_full ILIKE ? OR dict_counterparty.inn ILIKE ? ",
			"%"+data.Search+"%",
			"%"+data.Search+"%",
			"%"+data.Search+"%",
		)
	}

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (r Counterparty) GetAppCarrier(data dto.SearchCustomerFromActRequest, holdingUUID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("dict_counterparty").
		Select(`
            dict_counterparty.uuid,
            dict_counterparty.name,
            dict_counterparty.address_city AS info1,
            dict_counterparty.phone AS info2
        `).
		Joins("JOIN gen_client_by_holding ON gen_client_by_holding.counterparty_uuid = dict_counterparty.uuid").
		Where("gen_client_by_holding.holding_uuid = ?", holdingUUID).
		Where("gen_client_by_holding.is_carrier = ?", 1).
		Where("dict_counterparty.deleted_at IS NULL").
		Order("dict_counterparty.name").
		Offset(data.Page * data.PerPage).
		Limit(data.PerPage)

	if data.Search != "" {
		query = query.Where("dict_counterparty.name ILIKE ? OR dict_counterparty.name_full ILIKE ? OR dict_counterparty.inn ILIKE ? ",
			"%"+data.Search+"%",
			"%"+data.Search+"%",
			"%"+data.Search+"%",
		)
	}

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
