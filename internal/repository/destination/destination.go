package destination

import (
	"api-api3-single/internal/dto"

	"gorm.io/gorm"
)

type Destination struct {
	db *gorm.DB
}

func NewDestination(db *gorm.DB) Destination {
	return Destination{db: db}
}

func (r Destination) GetAllForV2App(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("need_destination").
		Select(`
            uuid,
            name,
            name_work as info1,
            address_short as info2
        `).
		Where("deleted_at IS NULL").
		Order("name").
		Order("name_work").
		Offset(req.Page * req.PerPage).
		Limit(req.PerPage)

	if req.Search != "" {
		query.Where("name ilike ? or name_work ilike ?", req.Search, req.Search)
	}

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
