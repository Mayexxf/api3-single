package individual

import (
	"api-api3-single/internal/delivery/mapper"
	"api-api3-single/internal/delivery/middleware"
	"api-api3-single/internal/delivery/response"
	"api-api3-single/internal/dto"
	"api-api3-single/internal/entity"
	"go/types"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Service interface {
	VehiclesByUUID(individualUUID uuid.UUID) ([]entity.Vehicles, error)
	FindIndividualByINN(inn string) (string, error)
}

type Handler struct {
	service Service
}

func New(service Service) Handler {
	return Handler{service: service}
}

func (r Handler) VehicleByIndividual(c echo.Context) error {
	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	vehicles, err := r.service.VehiclesByUUID(authUser.UserUUID)
	if err != nil {
		return err
	}

	resp := response.Default[[]response.VehiclesByIndividual, *types.Nil]{
		Data: mapper.MapVehiclesByIndividualResponseFormEntity(vehicles),
	}
	return c.JSON(http.StatusOK, resp)
}

func (r Handler) Driver(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) FIOByInn(c echo.Context) error {
	var req FIOByInnRequest

	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	nameFull, err := r.service.FindIndividualByINN(req.Inn)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, mapFIOByInnResponse(nameFull))
}
