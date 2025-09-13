package pool

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
}

func New() Handler {
	return Handler{}
}

func (r Handler) Result(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
