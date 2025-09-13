package landing

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
}

func New() Handler {
	return Handler{}
}

func (r Handler) CallBack(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) LandingData(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) GetStatistic(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
