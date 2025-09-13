package model

type GenUser struct {
	UUID             string   `json:"uuid" gorm:"type:uuid;primaryKey"`
	CounterpartyUUID *string  `json:"counterparty_uuid" gorm:"type:uuid"`
	UserName         string   `json:"user_name" gorm:"type:varchar(100);not null"`
	Login            string   `json:"login" gorm:"type:varchar(11);unique;not null"`
	Phone            string   `json:"phone" gorm:"type:varchar(11);not null"`
	PasswordHash     string   `json:"password_hash" gorm:"type:varchar(255);not null"`
	PushID           *string  `json:"push_id" gorm:"type:varchar(255)"`
	DeviceID         *string  `json:"device_id" gorm:"type:varchar(255)"`
	Role             int16    `json:"role" gorm:"type:smallint;not null"`
	AppOS            *string  `json:"app_os" gorm:"type:varchar(10)"`
	AppVersion       *float64 `json:"app_version" gorm:"type:numeric(10,4)"`
	CreatedAtApp     int64    `json:"created_at_app" gorm:"default:0;not null"`
	UpdatedAtApp     int64    `json:"updated_at_app" gorm:"default:0;not null"`
	CreatedAtSite    int64    `json:"created_at_site" gorm:"default:0;not null"`
	UpdatedAtSite    int64    `json:"updated_at_site" gorm:"default:0;not null"`
	StRoleUUID       string   `json:"st_role_uuid" gorm:"type:uuid;not null"`
	HoldingUUID      string   `json:"holding_uuid" gorm:"type:uuid;not null"`
	RightUUID        string   `json:"right_uuid" gorm:"type:uuid;not null"`
	AuthKey          *string  `json:"auth_key" gorm:"type:varchar(255)"`
	UpdatedAt        int64    `json:"updated_at" gorm:"default:0;not null"`
	CreatedAt        int64    `json:"created_at" gorm:"default:0;not null"`
	DeletedAt        *int64   `json:"deleted_at" gorm:"default:null"`
}

func (GenUser) TableName() string {
	return "gen_user"
}
