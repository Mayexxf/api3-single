package model

import "github.com/google/uuid"

type NeedDestination struct {
	UUID          uuid.UUID  `gorm:"type:uuid;primaryKey;column:uuid;not null" json:"uuid"`
	Name          string     `gorm:"type:varchar(255);not null" json:"name"`                                                   // Наименование
	Address       string     `gorm:"type:varchar(255);not null" json:"address"`                                                // Адрес
	Lat           float64    `gorm:"type:numeric(27,17);not null;default:0" json:"lat"`                                        // Широта
	Lon           float64    `gorm:"type:numeric(27,17);not null;default:0" json:"lon"`                                        // Долгота
	RegionUUID    *uuid.UUID `gorm:"type:uuid;column:region_uuid" json:"region_uuid"`                                          // Идентификатор региона
	UpdatedAt     int64      `gorm:"type:bigint;not null;default:0" json:"updated_at"`                                         // Дата изменения
	CreatedAt     int64      `gorm:"type:bigint;not null;default:0" json:"created_at"`                                         // Дата создания
	DeletedAt     *int64     `gorm:"type:bigint" json:"deleted_at"`                                                            // Дата удаления
	AddressShort  string     `gorm:"type:varchar(100);not null;default:''" json:"address_short"`                               // Адрес (Улица и дом)
	NameWork      string     `gorm:"type:varchar(100);not null;default:''" json:"name_work"`                                   // Рабочее наименование
	NameBuh       string     `gorm:"type:varchar(200);not null;default:''" json:"name_buh"`                                    // Наименование для печатных форм бухгалтерии
	RegionSubUUID uuid.UUID  `gorm:"type:uuid;not null;default:'00000000-0000-0000-0000-000000000000'" json:"region_sub_uuid"` // Район или город для поиска
	Company       string     `gorm:"type:varchar(100);not null;default:''" json:"company"`                                     // Наименование предприятия
	HoursFrom     *int64     `gorm:"type:bigint" json:"hours_from"`                                                            // Часы работы С
	HoursTo       *int64     `gorm:"type:bigint" json:"hours_to"`                                                              // Часы работы по
}

// TableName указывает имя таблицы для GORM
func (NeedDestination) TableName() string {
	return "need_destination"
}
