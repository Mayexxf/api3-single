package banner

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
}

func New() Handler {
	return Handler{}
}

func (r Handler) View(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func (r Handler) Viewed(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
