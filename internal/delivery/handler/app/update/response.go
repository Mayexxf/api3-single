package update

import "github.com/google/uuid"

// AppInfoResponse основной ответ
type AppInfoResponse struct {
	UpdateAppInfo AppInfo `json:"update_app_info"`
}

type AppInfo struct {
	User    AppUser       `json:"user"`
	Version []AppVersions `json:"version"`
}

type AppVersions struct {
	OS       string `json:"os"`
	Actual   string `json:"actual"`
	Critical string `json:"critical"`
}

// AppUser — вложенная структура с информацией о пользователе
type AppUser struct {
	Name             string    `json:"name"`
	Role             int       `json:"role"`
	UUID             uuid.UUID `json:"uuid"`
	Phone            *string   `json:"phone"`
	CounterpartyName string    `json:"counterpartyname"`
	Email            string    `json:"email"`
	Birthday         *int64    `json:"birthday,omitempty"`
	ReservStatus     int       `json:"reserv_status"`
	HoldingUUID      uuid.UUID `json:"holding_uuid"`
	PollUUID         uuid.UUID `json:"poll_uuid"`
	Login            string    `json:"login"`
	BannerUUID       uuid.UUID `json:"banner_uuid"`
}
