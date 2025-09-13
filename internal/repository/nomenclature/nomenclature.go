package nomenclature

import (
	"api-api3-single/internal/dto"

	"gorm.io/gorm"
)

type Nomenclature struct {
	db *gorm.DB
}

func NewNomenclature(db *gorm.DB) Nomenclature {
	return Nomenclature{db: db}
}

func (r Nomenclature) SearchNomenclature(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("dict_nomenclature").
		Select(`
            uuid,
            name,
            '' AS info1,
            '' AS info2
        `).
		Where("dict_nomenclature.service = ?", req.Service).
		Where("deleted_at IS NULL").
		Order("dict_nomenclature.name ASC").
		Offset(req.Page * req.PerPage).
		Limit(req.PerPage)

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
