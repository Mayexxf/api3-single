package model

import (
	"github.com/google/uuid"
)

// VappGenUser представляет структуру для представления vapp_gen_user
type VappGenUser struct {
	UUID                 uuid.UUID `gorm:"type:uuid;primaryKey;column:uuid" json:"uuid"`
	CounterpartyUUID     uuid.UUID `gorm:"type:uuid;column:counterparty_uuid" json:"counterparty_uuid"`
	UserName             string    `gorm:"type:varchar;column:user_name" json:"user_name"`
	Login                string    `gorm:"type:varchar;column:login" json:"login"`
	Phone                string    `gorm:"type:varchar;column:phone" json:"phone"`
	PhoneSMS             *string   `gorm:"type:varchar;column:phone_sms" json:"phone_sms"`
	PasswordHash         string    `gorm:"type:varchar;column:password_hash" json:"password_hash"`
	PushID               string    `gorm:"type:varchar;column:push_id" json:"push_id"`
	DeviceID             string    `gorm:"type:varchar;column:device_id" json:"device_id"`
	Role                 int       `gorm:"type:int;column:role" json:"role"`
	AppOS                string    `gorm:"type:varchar;column:app_os" json:"app_os"`
	AppVersion           string    `gorm:"type:varchar;column:app_version" json:"app_version"`
	CreatedAtApp         *int64    `gorm:"type:timestamp;column:created_at_app" json:"created_at_app"`
	UpdatedAtApp         *int64    `gorm:"type:timestamp;column:updated_at_app" json:"updated_at_app"`
	CreatedAtSite        *int64    `gorm:"type:timestamp;column:created_at_site" json:"created_at_site"`
	UpdatedAtSite        *int64    `gorm:"type:timestamp;column:updated_at_site" json:"updated_at_site"`
	StRoleUUID           uuid.UUID `gorm:"type:uuid;column:st_role_uuid" json:"st_role_uuid"`
	HoldingUUID          uuid.UUID `gorm:"type:uuid;column:holding_uuid" json:"holding_uuid"`
	RightUUID            uuid.UUID `gorm:"type:uuid;column:right_uuid" json:"right_uuid"`
	AuthKey              string    `gorm:"type:varchar;column:auth_key" json:"auth_key"`
	UpdatedAt            *int64    `gorm:"type:timestamp;column:updated_at" json:"updated_at"`
	CreatedAt            *int64    `gorm:"type:timestamp;column:created_at" json:"created_at"`
	DeletedAt            *int64    `gorm:"index;column:deleted_at" json:"deleted_at"`
	CounterpartyNameFull string    `gorm:"type:varchar;column:counterparty_name_full" json:"counterparty_name_full"`
	Email                string    `gorm:"type:varchar;column:email" json:"email"`
	UserNameFull         string    `gorm:"type:varchar;column:user_name_full" json:"user_name_full"`
	Birthday             *int64    `gorm:"type:date;column:birthday" json:"birthday"`
	PaspStatusUUID       uuid.UUID `gorm:"type:uuid;column:pasp_status_uuid" json:"pasp_status_uuid"`
	VuStatusUUID         uuid.UUID `gorm:"type:uuid;column:vu_status_uuid" json:"vu_status_uuid"`
	InnStatusUUID        uuid.UUID `gorm:"type:uuid;column:inn_status_uuid" json:"inn_status_uuid"`
	BrStatusUUID         uuid.UUID `gorm:"type:uuid;column:br_status_uuid" json:"br_status_uuid"`
	SelfieStatusUUID     uuid.UUID `gorm:"type:uuid;column:selfie_status_uuid" json:"selfie_status_uuid"`
	ReservStatus         int       `gorm:"type:int;column:reserv_status" json:"reserv_status"`
	PollUUID             uuid.UUID `gorm:"type:uuid;column:poll_uuid" json:"poll_uuid"`
	BannerUUID           uuid.UUID `gorm:"type:uuid;column:banner_uuid" json:"banner_uuid"`
}

// TableName указывает имя таблицы для GORM
func (VappGenUser) TableName() string {
	return "vapp_gen_user"
}
