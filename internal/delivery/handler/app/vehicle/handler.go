package vehicle

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Service interface {
}

type Handler struct {
}

func (r Handler) View(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
