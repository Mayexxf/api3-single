package document

import (
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Repository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewGenDocumentShortage(db *gorm.DB, logger *zap.Logger) Repository {
	return Repository{db: db, logger: logger}
}

func (r Repository) GetDocumentShortage(contractUUID string, nomenclatureUUID string, transportationTypeUUID string) (map[string]interface{}, error) {
	var result map[string]interface{}

	q := `SELECT shortage_limit, shortage_okei_uuid, cargo_cost, cargo_okei_uuid, storage_okei.name as shortage_okei_name, cargp_okei.name as cargo_okei_name
		  FROM gen_document_shortage
		  LEFT JOIN dict_okei cargp_okei ON gen_document_shortage.cargo_okei_uuid = cargp_okei.uuid
		  LEFT JOIN dict_okei storage_okei ON gen_document_shortage.shortage_okei_uuid = storage_okei.uuid
		  WHERE document_uuid = ? AND nomenclature_uuid = ? AND transportation_type_uuid = ?
		  LIMIT 1`

	err := r.db.Raw(q, contractUUID, nomenclatureUUID, transportationTypeUUID).Scan(&result).Error
	if err == nil && result != nil {
		return result, nil
	}

	err = r.db.Raw(q, contractUUID, "00000000-0000-0000-0000-000000000000", transportationTypeUUID).Scan(&result).Error
	if err != nil {
		return nil, err
	}

	return result, nil
}
