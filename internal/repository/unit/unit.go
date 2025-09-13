package unit

import (
	"api-api3-single/internal/dto"

	"gorm.io/gorm"
)

type Unit struct {
	db *gorm.DB
}

func NewUnit(db *gorm.DB) Unit {
	return Unit{db: db}
}

func (r Unit) SearchApp(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("dict_units").
		Select(`
            uuid,
            name,
            '' AS info1,
            '' AS info2
        `).
		Where("dict_units.nomenclature_uuid = ?", req.NomenclatureUUID).
		Order("dict_units.name ASC").
		Limit(req.PerPage).Offset(req.Page * req.PerPage)

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
