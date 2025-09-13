package update

import (
	"api-api3-single/internal/delivery/middleware"
	"api-api3-single/internal/dto"
	"api-api3-single/internal/repository/app_version"
	"api-api3-single/internal/repository/user"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Service interface {
	UpdateAppInfo(userUUID uuid.UUID, pushID *string, os string, appVersion float64) (user.VAppGenUser, []app_version.DictAppVersion, error)
}

type Handler struct {
	service Service
}

func New(service Service) Handler {
	return Handler{service: service}
}

func (r Handler) AppInfo(c echo.Context) error {
	var req AppInfoRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	authUser := c.Get(middleware.ContextKeyAuthUser).(dto.AuthUser)

	vAppUser, appVersions, err := r.service.UpdateAppInfo(authUser.UserUUID, req.PushID, req.OS, req.Version)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, mapAppInfoResponse(vAppUser, appVersions))
}
