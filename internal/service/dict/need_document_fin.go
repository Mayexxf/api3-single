package dict

import (
	"api-api3-single/internal/dto"
	"api-api3-single/internal/model"
	"errors"

	"go.uber.org/zap"
)

type UserRepository interface {
	GetByUUID(uuid string) (model.GenUser, error)
}

type NeedDocumentFinRepository interface {
	SearchCustomerFromAct(data dto.SearchCustomerFromActRequest, counterpartyUUID string) ([]map[string]interface{}, error)
	SearchHoldingFromDocumentCarrier(data dto.SearchCustomerFromActRequest, counterpartyUUID string) ([]map[string]interface{}, error)
}

type DocumentRepository interface {
	SearchCustomerFromContractAdd(req dto.SearchCustomerFromActRequest, counterpartUUID string) ([]map[string]interface{}, error)
	SearchCustomerFromContract(req dto.SearchCustomerFromActRequest, counterpartUUID string) ([]map[string]interface{}, error)
	SearchContractsApp(req dto.SearchCustomerFromActRequest, holdingUUID string) ([]map[string]interface{}, error)
}

type CounterpartyRepo interface {
	GetAppCustomer(data dto.SearchCustomerFromActRequest, holdingUUID string) ([]map[string]interface{}, error)
	GetAppCarrier(data dto.SearchCustomerFromActRequest, holdingUUID string) ([]map[string]interface{}, error)
}

type DestinationRepo interface {
	GetAllForV2App(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error)
}

type NomenclatureRepo interface {
	SearchNomenclature(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error)
}

type OkeiRepo interface {
	SearchApp(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error)
}

type UnitRepo interface {
	SearchApp(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error)
}

type NeedDocumentFin struct {
	logger         *zap.Logger
	userRepo       UserRepository
	needDocFinRepo NeedDocumentFinRepository
	docRepo        DocumentRepository
	counterparty   CounterpartyRepo
	destination    DestinationRepo
	nomenclature   NomenclatureRepo
	okei           OkeiRepo
	unit           UnitRepo
}

func NewNeedDocumentFin(
	logger *zap.Logger,
	userRepo UserRepository,
	needDocFinRepo NeedDocumentFinRepository,
	docRepo DocumentRepository,
	counterparty CounterpartyRepo,
	destination DestinationRepo,
	nomenclature NomenclatureRepo,
	okei OkeiRepo,
	unit UnitRepo,
) NeedDocumentFin {
	return NeedDocumentFin{
		logger:         logger,
		userRepo:       userRepo,
		needDocFinRepo: needDocFinRepo,
		docRepo:        docRepo,
		counterparty:   counterparty,
		destination:    destination,
		nomenclature:   nomenclature,
		okei:           okei,
		unit:           unit,
	}
}

func (r NeedDocumentFin) GetNeedDocumentFin(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error) {
	user, err := r.userRepo.GetByUUID(userUUID)
	if err != nil {
		r.logger.Error("GetUserGyUUID", zap.Error(err))
		return nil, err
	}

	if user.CounterpartyUUID == nil {
		r.logger.Error("user.CounterpartyUUID is nil")
		return nil, errors.New("user.CounterpartyUUID is nil")
	}

	return r.needDocFinRepo.SearchCustomerFromAct(req, *user.CounterpartyUUID)
}

func (r NeedDocumentFin) SearchContracts(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error) {
	user, err := r.userRepo.GetByUUID(userUUID)
	if err != nil {
		r.logger.Error("GetUserGyUUID", zap.Error(err))
		return nil, err
	}

	return r.docRepo.SearchContractsApp(req, user.HoldingUUID)
}

func (r NeedDocumentFin) SearchNomenclature(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error) {
	return r.nomenclature.SearchNomenclature(req)
}

func (r NeedDocumentFin) SearchCustomerFromContractAdd(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error) {
	user, err := r.userRepo.GetByUUID(userUUID)
	if err != nil {
		r.logger.Error("GetUserGyUUID", zap.Error(err))
		return nil, err
	}

	if user.CounterpartyUUID == nil {
		r.logger.Error("user.CounterpartyUUID is nil")
		return nil, errors.New("user.CounterpartyUUID is nil")
	}

	return r.docRepo.SearchCustomerFromContractAdd(req, *user.CounterpartyUUID)
}

func (r NeedDocumentFin) SearchCustomerFromContract(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error) {
	user, err := r.userRepo.GetByUUID(userUUID)
	if err != nil {
		r.logger.Error("GetUserGyUUID", zap.Error(err))
		return nil, err
	}

	if user.CounterpartyUUID == nil {
		r.logger.Error("user.CounterpartyUUID is nil")
		return nil, errors.New("user.CounterpartyUUID is nil")
	}

	return r.docRepo.SearchCustomerFromContract(req, *user.CounterpartyUUID)
}

func (r NeedDocumentFin) SearchHoldingFromDocumentCarrier(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error) {
	user, err := r.userRepo.GetByUUID(userUUID)
	if err != nil {
		r.logger.Error("GetUserGyUUID", zap.Error(err))
		return nil, err
	}

	if user.CounterpartyUUID == nil {
		r.logger.Error("user.CounterpartyUUID is nil")
		return nil, errors.New("user.CounterpartyUUID is nil")
	}

	return r.needDocFinRepo.SearchHoldingFromDocumentCarrier(req, *user.CounterpartyUUID)
}

func (r NeedDocumentFin) GetAppCustomer(req dto.SearchCustomerFromActRequest, holdingUUID string) ([]map[string]interface{}, error) {
	return r.counterparty.GetAppCustomer(req, holdingUUID)
}

func (r NeedDocumentFin) GetAppCarrier(req dto.SearchCustomerFromActRequest, holdingUUID string) ([]map[string]interface{}, error) {
	return r.counterparty.GetAppCarrier(req, holdingUUID)
}

func (r NeedDocumentFin) GetAllForV2App(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error) {
	return r.destination.GetAllForV2App(req)
}

func (r NeedDocumentFin) SearchOkei(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error) {
	return r.okei.SearchApp(req)
}

func (r NeedDocumentFin) SearchUnit(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error) {
	return r.unit.SearchApp(req)
}
