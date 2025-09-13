package dict

import (
	"api-api3-single/internal/dto"
	"gorm.io/gorm"
)

const docTypeActUUID = "348a58b5-df53-11e9-80c8-00155d1e1505"

type NeedDocumentFin struct {
	db *gorm.DB
}

func NewNeedDocumentFin(db *gorm.DB) NeedDocumentFin {
	return NeedDocumentFin{db: db}
}

func (r NeedDocumentFin) SearchCustomerFromAct(data dto.SearchCustomerFromActRequest, counterpartyUUID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("need_document_fin").
		Select(`
            need_document_fin.organisation_uuid as uuid,
            organisation.name as name,
            holding.name as info1,
            '' as info2
        `).
		Joins("JOIN dict_organisation AS organisation ON organisation.uuid = need_document_fin.organisation_uuid").
		Joins("JOIN dict_holding AS holding ON holding.uuid = organisation.holding_uuid").
		Where("need_document_fin.doc_type_uuid = ?", docTypeActUUID).
		Where("need_document_fin.deleted_at IS NULL").
		Where("need_document_fin.sign_status_uuid IS NOT NULL").
		Where("need_document_fin.counterparty_uuid = ?", counterpartyUUID).
		Where("need_document_fin.deleted_at IS NULL").
		Group("need_document_fin.organisation_uuid, organisation.name, holding.name").
		Order("name").
		Order("info1").
		Offset(data.Page * data.PerPage).
		Limit(data.PerPage)

	if len(data.Customer) > 0 {
		query = query.Where("organisation.uuid IN ?", data.Customer)
	}
	if data.Search != "" {
		query = query.Where("organisation.name ILIKE ? OR holding.name ILIKE ?", "%"+data.Search+"%", "%"+data.Search+"%")
	}

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (r NeedDocumentFin) SearchHoldingFromDocumentCarrier(data dto.SearchCustomerFromActRequest, counterpartyUUID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("need_document_fin").
		Select(`
            holding.uuid AS uuid,
            holding.name AS name,
            '' AS info1,
            '' AS info2
        `).
		Joins("JOIN dict_organisation AS organisation ON organisation.uuid = need_document_fin.organisation_uuid").
		Joins("JOIN dict_holding AS holding ON holding.uuid = organisation.holding_uuid").
		Where("need_document_fin.doc_type_uuid = ?", docTypeActUUID).
		Where("need_document_fin.deleted_at IS NULL").
		Where("need_document_fin.is_supplier = ?", 1).
		Where("need_document_fin.counterparty_uuid = ?", counterpartyUUID).
		Where("need_document_fin.deleted_at IS NULL").
		Group("holding.uuid, holding.name").
		Order("name").
		Order("info1").
		Offset(data.Page * data.PerPage).
		Limit(data.PerPage)

	if len(data.Customer) > 0 {
		query = query.Where("organisation.uuid IN ?", data.Customer)
	}
	if data.Search != "" {
		query = query.Where("organisation.name ILIKE ? OR holding.name ILIKE ?", "%"+data.Search+"%", "%"+data.Search+"%")
	}

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
