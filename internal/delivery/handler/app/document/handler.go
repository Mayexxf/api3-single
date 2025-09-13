package document

import (
	"api-api3-single/internal/delivery/middleware"
	"api-api3-single/internal/delivery/response"
	"api-api3-single/internal/dto"
	"go/types"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type DictNeedDocFin interface {
	GetNeedDocumentFin(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error)
	SearchCustomerFromContractAdd(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error)
	SearchCustomerFromContract(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error)
	SearchHoldingFromDocumentCarrier(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error)
	GetAppCustomer(req dto.SearchCustomerFromActRequest, holdingUUID string) ([]map[string]interface{}, error)
	GetAppCarrier(req dto.SearchCustomerFromActRequest, holdingUUID string) ([]map[string]interface{}, error)
	GetAllForV2App(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error)
	SearchContracts(req dto.SearchCustomerFromActRequest, userUUID string) ([]map[string]interface{}, error)
	SearchNomenclature(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error)
	SearchOkei(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error)
	SearchUnit(req dto.SearchCustomerFromActRequest) ([]map[string]interface{}, error)
}

type Service interface {
	GetDocumentShortageService(contractUUID string, nomenclatureUUID string, transportationTypeUUID string) (map[string]interface{}, error)
}

type DocService interface {
	GetByUserUUID(userUUID uuid.UUID) ([]response.Doc, error)
}

type Handler struct {
	service        Service
	dictNeedDocFin DictNeedDocFin
	docService     DocService
}

func New(service Service, dictNeedDocFin DictNeedDocFin, docService DocService) Handler {
	return Handler{service: service, dictNeedDocFin: dictNeedDocFin, docService: docService}
}

func (r Handler) DocumentShortage(c echo.Context) error {
	req := struct {
		ContractUUID           string `query:"contract_uuid" validate:"required"`
		NomenclatureUUID       string `query:"nomenclature_uuid" validate:"required"`
		TransportationTypeUUID string `query:"transportation_type_uuid" validate:"required"`
	}{}

	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)
	if authUser.Role != 50 {
		return echo.NewHTTPError(http.StatusUnauthorized, "Нет доступа")
	}

	gds, err := r.service.GetDocumentShortageService(req.ContractUUID, req.NomenclatureUUID, req.TransportationTypeUUID)
	if err != nil {
		return err
	}

	resp := response.Default[map[string]interface{}, *types.Nil]{
		Data: gds,
	}

	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchCustomerFromAct(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}

	if err := c.Bind(&req); err != nil {
		return err
	}

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	finData, err := r.dictNeedDocFin.GetNeedDocumentFin(req, authUser.UserUUID.String())
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchCustomerFromContractAdd(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	finData, err := r.dictNeedDocFin.SearchCustomerFromContractAdd(req, authUser.UserUUID.String())
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchCustomerFromContract(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	finData, err := r.dictNeedDocFin.SearchCustomerFromContract(req, authUser.UserUUID.String())
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchContractFromDocumentCarrier(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	finData, err := r.dictNeedDocFin.SearchHoldingFromDocumentCarrier(req, authUser.UserUUID.String())
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchCustomer(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	finData, err := r.dictNeedDocFin.GetAppCustomer(req, authUser.HoldingUUID.String())
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchCarrier(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	finData, err := r.dictNeedDocFin.GetAppCarrier(req, authUser.HoldingUUID.String())
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchDestination(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	finData, err := r.dictNeedDocFin.GetAllForV2App(req)
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchContracts(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	finData, err := r.dictNeedDocFin.SearchContracts(req, authUser.UserUUID.String())
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchNomenclature(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	finData, err := r.dictNeedDocFin.SearchNomenclature(req)
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchOkei(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	finData, err := r.dictNeedDocFin.SearchOkei(req)
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) SearchUnits(c echo.Context) error {
	req := dto.SearchCustomerFromActRequest{}
	if err := c.Bind(&req); err != nil {
		return err
	}

	finData, err := r.dictNeedDocFin.SearchUnit(req)
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{Data: finData}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) ScanDocs(c echo.Context) error {

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	docs, err := r.docService.GetByUserUUID(authUser.UserUUID)
	if err != nil {
		return err
	}

	resp := response.Default[[]response.Doc, *types.Nil]{
		Data: docs,
	}

	return c.JSON(http.StatusOK, resp)
}

func (r Handler) GetContractStatus(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetActCarrier(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetContractAddCarrier(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetContractCarrier(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetPaymentCarrier(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetPaymentDetailCarrier(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
