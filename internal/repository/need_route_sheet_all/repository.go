package need_route_sheet_all

import (
	"api-api3-single/internal/delivery/handler/app/need"
	"api-api3-single/internal/model"
	"github.com/google/uuid"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewNeedRouteSheetAll(db *gorm.DB) Repository {
	return Repository{db: db}
}

func (r Repository) GetNeedRouteSheetAll(uuid uuid.UUID) (model.VNeedRouteSheetAll, error) {
	var result model.VNeedRouteSheetAll

	return result, r.db.Where(uuid).First(&result).Error
}

func (r Repository) GetRouteSheetInfo(post need.GetNeedInfoRequest) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	types := []string{
		"bc63a0b8-b477-11eb-80d2-00155d3b3502", //Платежное поручение исходящее
		"bc63a0bc-b477-11eb-80d2-00155d3b3502", //Платежное поручение входящее
		"bc63a0b9-b477-11eb-80d2-00155d3b3502", //Взаимозачет задолженности
		"bc63a0ba-b477-11eb-80d2-00155d3b3502", //Расходный кассовый ордер
		"bc63a0bb-b477-11eb-80d2-00155d3b3502", //Приходный кассовый ордер
	}
	query := r.db.Table("need_document_fin").
		Select(`
			need_document_fin.date,
            doc_by_sheet.amount
		`).
		Joins("JOIN need_document_by_route_sheet as doc_by_sheet ON doc_by_sheet.document_uuid = need_document_fin.uuid").
		Where("doc_by_sheet.route_sheet_uuid = ?", post.UUID).
		Where("need_document_fin.counterparty_uuid = ?", post.CounterpartyUUID).
		Where("need_document_fin.doc_type_uuid IN ?", types)

	return result, query.Scan(&result).Error
}
