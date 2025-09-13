package middleware

import (
	"api-api3-single/internal/dto"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const ContextKeyAuthUser = "authUser"

type User struct{}

func NewUser() *User {
	return &User{}
}

func (u *User) Process(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if (len(c.Request().Header["X-User-Uuid"]) == 0 || c.Request().Header["X-User-Uuid"][0] == "") ||
			(len(c.Request().Header["X-Holding-Uuid"]) == 0) || c.Request().Header["X-Holding-Uuid"][0] == "" {
			return echo.ErrUnauthorized
		}

		au := dto.AuthUser{
			UserUUID:    uuid.MustParse(c.Request().Header["X-User-Uuid"][0]),
			HoldingUUID: uuid.MustParse(c.Request().Header["X-Holding-Uuid"][0]),
		}

		if len(c.Request().Header["X-Role"]) > 0 {
			parseUint, err := strconv.ParseUint(c.Request().Header["X-Role"][0], 10, 32)
			if err != nil {
				return err
			}
			au.Role = uint32(parseUint)
		}

		c.Set(ContextKeyAuthUser, au)

		return next(c)
	}
}
