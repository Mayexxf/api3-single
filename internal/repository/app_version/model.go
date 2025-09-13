package app_version

import "github.com/google/uuid"

// DictAppVersion представляет строку из таблицы dict_app_version
type DictAppVersion struct {
	UUID      uuid.UUID `gorm:"type:uuid;primaryKey;column:uuid" json:"uuid"`              // Идентификатор
	OS        string    `gorm:"type:varchar(10);column:os" json:"os"`                      // Наименование ОС
	Actual    string    `gorm:"type:varchar(10);column:actual" json:"actual"`              // Актуальная версия
	Critical  string    `gorm:"type:varchar(10);column:critical" json:"critical"`          // Критическая версия
	UpdatedAt int64     `gorm:"type:bigint;column:updated_at" json:"updated_at"`           // Дата изменения
	CreatedAt int64     `gorm:"type:bigint;column:created_at" json:"created_at"`           // Дата создания
	DeletedAt *int64    `gorm:"type:bigint;column:deleted_at" json:"deleted_at,omitempty"` // Дата удаления
}

// TableName указывает имя таблицы для GORM
func (DictAppVersion) TableName() string {
	return "dict_app_version"
}
