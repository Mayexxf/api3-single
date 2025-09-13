package document

import (
	"api-api3-single/internal/dto"

	"gorm.io/gorm"
)

const typeContractAdd = "4a4470ca-a222-11eb-80de-00155d1e150e"
const typeCarrierContractAdd = "4a4470ca-a222-11eb-80de-00155d1e150e"
const typeCarrierContract = "c2773e42-ca4e-11e9-80c8-00155d1e1505"
const typeActive = "a29cd6bd-22da-ef06-4845-9b1203669bdf"

type Document struct {
	db *gorm.DB
}

func NewDocument(db *gorm.DB) Document {
	return Document{db: db}
}

func (r Document) SearchCustomerFromContractAdd(req dto.SearchCustomerFromActRequest, counterpartUUID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("gen_document").
		Select(`
            gen_document.organisation_uuid AS uuid,
            o.name AS name,
            h.name AS info1,
            '' AS info2
        `).
		Joins("JOIN dict_organisation AS o ON o.uuid = gen_document.organisation_uuid").
		Joins("JOIN dict_holding AS h ON h.uuid = o.holding_uuid").
		Where("gen_document.doc_type_uuid = ?", typeContractAdd).
		Where("gen_document.sign_status_uuid != ?", "00000000-0000-0000-0000-000000000000").
		Where("gen_document.counterparty_uuid = ?", counterpartUUID).
		Where("gen_document.deleted_at IS NULL")

	if req.Search != "" {
		likeSearch := "%" + req.Search + "%"
		query = query.Where(`
            (o.name ILIKE ? OR h.name ILIKE ?)
        `, likeSearch, likeSearch)
	}

	query = query.
		Group("gen_document.organisation_uuid, o.name, h.name").
		Order("o.name DESC").
		Order("h.name DESC").
		Offset(req.Page * req.PerPage).
		Limit(req.PerPage)

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (r Document) SearchCustomerFromContract(req dto.SearchCustomerFromActRequest, counterpartUUID string) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("gen_document").
		Select(`
            gen_document.organisation_uuid AS uuid,
            o.name AS name,
            h.name AS info1,
            '' AS info2
        `).
		Joins("JOIN dict_organisation AS o ON o.uuid = gen_document.organisation_uuid").
		Joins("JOIN dict_holding AS h ON h.uuid = o.holding_uuid").
		Where("gen_document.doc_type_uuid = ?", typeCarrierContract).
		Where("gen_document.sign_status_uuid != ?", "00000000-0000-0000-0000-000000000000").
		Where("gen_document.counterparty_uuid = ?", counterpartUUID).
		Where("gen_document.deleted_at IS NULL").
		Group("gen_document.organisation_uuid, o.name, h.name").
		Order("o.name").
		Order("h.name").
		Offset(req.Page * req.PerPage).
		Limit(req.PerPage)

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

func (r Document) SearchContractsApp(
	req dto.SearchCustomerFromActRequest,
	holdingUUID string,
) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	query := r.db.Table("gen_document").
		Select(`
            gen_document.uuid,
            gen_document.name,
            '' AS info1,
            '' AS info2
        `).
		Joins("JOIN dict_organisation ON dict_organisation.uuid = gen_document.organisation_uuid").
		Where("gen_document.doc_type_uuid = ?", typeCarrierContract).
		Where("gen_document.status_uuid = ?", typeActive).
		Where("gen_document.counterparty_uuid = ?", req.CounterpartyUUID).
		Where("gen_document.organisation_uuid = ?", req.OrganisationUUID).
		Where("dict_organisation.holding_uuid = ?", holdingUUID).
		Where("gen_document.deleted_at IS NULL").
		Order("gen_document.name").
		Offset(req.Page * req.PerPage).
		Limit(req.PerPage)

	if err := query.Scan(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
