package delivery

import (
	"api-api3-single/internal/delivery/response"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"github.com/labstack/echo/v4"
)

func ErrorHandler() func(err error, c echo.Context) {
	return func(err error, c echo.Context) {

		if !c.Response().Committed {
			if errors.Is(err, echo.ErrUnauthorized) {
				_ = c.JSON(http.StatusUnauthorized, response.NewError("Пользователь не авторизован"))
				return
			}

			var he *echo.HTTPError
			if errors.As(err, &he) {
				_ = c.JSON(he.Code, response.NewEchoError(he.Message, he.Error()))
				return
			}

			if errors.Is(err, pgx.ErrNoRows) {
				_ = c.JSON(http.StatusNotFound, response.NewError(err.Error()))
				return
			}

			if errors.Is(err, gorm.ErrRecordNotFound) {
				_ = c.JSON(http.StatusNotFound, response.NewError(err.Error()))
				return
			}

			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					_ = c.JSON(http.StatusConflict, response.NewError(pgErr.Message))
					return
				}
			}

			if errors.Is(err, gorm.ErrDuplicatedKey) {
				_ = c.JSON(http.StatusConflict, response.NewError(err.Error()))
				return
			}

			_ = c.JSON(http.StatusInternalServerError, response.NewError(err.Error()))
			return
		}
	}

}
