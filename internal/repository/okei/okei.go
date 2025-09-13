package okei

import (
	"api-api3-single/internal/dto"

	"gorm.io/gorm"
)

type Okei struct {
	db *gorm.DB
}

func NewOkei(db *gorm.DB) Okei {
	return Okei{db: db}
}

func (r Okei) SearchApp(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("dict_okei").
		Select("uuid, name").
		Limit(req.PerPage).
		Offset(req.Page * req.PerPage)

	if req.Search != "" {
		like := "%" + req.Search + "%"
		query = query.Where("name ILIKE ?", like)
	}

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
