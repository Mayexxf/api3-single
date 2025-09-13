package update

type AppInfoRequest struct {
	PushID  *string `json:"push_id"`
	OS      string  `json:"os" validate:"required"`
	Version float64 `json:"version" validate:"required"`
}
