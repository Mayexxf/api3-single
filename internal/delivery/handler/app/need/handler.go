package need

import (
	"api-api3-single/internal/delivery/middleware"
	"api-api3-single/internal/delivery/response"
	"api-api3-single/internal/dto"
	"api-api3-single/internal/model"
	"fmt"
	"go/types"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ServiceVNeed interface {
	GetNeedInfo(uuid string, holdingUUID string) (dto.NeedInfo, error)
	GetNeedCounterpartyPrivate(needUUID string) ([]map[string]interface{}, error)
	GetRouteSheetInfoAll(post GetNeedInfoRequest) (interface{}, error)
}

type ServiceNeed interface {
	Handle(needUUID string, role int) (map[string]interface{}, error)
	NeedDestinationShow(needDestinationUUID uuid.UUID) (*model.NeedDestination, error)
}

type Handler struct {
	service     ServiceVNeed
	needService ServiceNeed
}

func New(service ServiceVNeed, needService ServiceNeed) Handler {
	return Handler{service: service, needService: needService}
}

func (r Handler) GetInfo(c echo.Context) error {
	var req GetNeedInfoRequest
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

	needInfo, err := r.service.GetNeedInfo(req.UUID, authUser.HoldingUUID.String())
	if err != nil {
		return err
	}

	resp := response.Default[any, *types.Nil]{
		Data: needInfo,
	}

	return c.JSON(http.StatusOK, resp)
}

func (r Handler) GetCounterpartyPrivate(c echo.Context) error {
	req := struct {
		MeedUUID string `json:"need_uuid" validate:"required"`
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

	needInfo, err := r.service.GetNeedCounterpartyPrivate(req.MeedUUID)
	if err != nil {
		return err
	}

	resp := response.Default[[]map[string]interface{}, *types.Nil]{
		Data: needInfo,
	}

	return c.JSON(http.StatusOK, resp)
}

func (r Handler) View(c echo.Context) error {
	req := struct {
		NeedUUID string `json:"need_uuid" validate:"required"`
	}{}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	role := getRoleFromContext(c)

	data, err := r.needService.Handle(req.NeedUUID, role)
	if err != nil {
		return err
	}

	resp := response.Default[map[string]interface{}, *types.Nil]{
		Data: data,
	}

	return c.JSON(http.StatusOK, resp)
}

func (r Handler) DestinationShow(c echo.Context) error {
	uuidParam := c.Param("uuid")

	needDestinationUUID, err := uuid.Parse(uuidParam)
	if err != nil {
		return err
	}

	data, err := r.needService.NeedDestinationShow(needDestinationUUID)
	if err != nil {
		return err
	}

	resp := response.Default[*response.NeedDestinationShow, *types.Nil]{
		Data: response.MapNeedDestinationShowFromModelNeedDestination(data),
	}

	return c.JSON(http.StatusOK, resp)
}

func (r Handler) ShippingRegisterJournal(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) RouteSheet(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) NeedLike(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) RouteSheetV2(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) NeedByDates(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) NeedRouteSheetAll(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetRouteSheetInfo(c echo.Context) error {
	var req GetNeedInfoRequest

	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}
	fmt.Println(req)

	needInfo, err := r.service.GetRouteSheetInfoAll(req)
	if err != nil {
		return err
	}

	resp := response.Default[any, *types.Nil]{
		Data: needInfo,
	}

	return c.JSON(http.StatusOK, resp)
}

func (r Handler) GetRouteInfoForMap(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetRouteShortageInfo(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) NeedCounterPartyPeriod(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetMutualSettlementCarrier(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetMutualSettlementDetailCarrier(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func getRoleFromContext(c echo.Context) int {
	role := 0
	if len(c.Request().Header["Role"]) > 0 {
		roleStr := c.Request().Header["Role"][0]
		r, err := strconv.Atoi(roleStr)
		if err != nil {
			role = 0
		} else {
			role = r
		}
	}

	return role
}
