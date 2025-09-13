package model

import (
	"github.com/google/uuid"
)

type VNeedRouteSheetAll struct {
	UUID                  uuid.UUID `gorm:"column:uuid"`
	Number                string    `gorm:"column:number"`
	Date                  int64     `gorm:"column:date"`
	DateLoading           int64     `gorm:"column:date_loading"`
	DateUnloading         int64     `gorm:"column:date_unloading"`
	VolumeLoading         float64   `gorm:"column:volume_loading"`
	VolumeUnloading       float64   `gorm:"column:volume_unloading"`
	NeedFlightID          int64     `gorm:"column:need_flight_id"`
	NeedUUID              uuid.UUID `gorm:"column:need_uuid"`
	HoldingUUID           uuid.UUID `gorm:"column:holding_uuid"`
	HoldingName           string    `gorm:"column:holding_name"`
	OrganisationUUID      uuid.UUID `gorm:"column:organisation_uuid"`
	OrganisationName      string    `gorm:"column:organisation_name"`
	CounterpartyUUID      uuid.UUID `gorm:"column:counterparty_uuid"`
	CounterpartyName      string    `gorm:"column:counterparty_name"`
	CounterpartyPhone     string    `gorm:"column:counterparty_phone"`
	ContractUUID          uuid.UUID `gorm:"column:contract_uuid"`
	ContractNumber        string    `gorm:"column:contract_number"`
	ContractDate          int64     `gorm:"column:contract_date"`
	IndividualUUID        uuid.UUID `gorm:"column:individual_uuid"`
	IndividualName        string    `gorm:"column:individual_name"`
	IndividualNameFull    string    `gorm:"column:individual_name_full"`
	IndividualPhone       string    `gorm:"column:individual_phone"`
	TruckUUID             uuid.UUID `gorm:"column:truck_uuid"`
	TruckNumber           string    `gorm:"column:truck_number"`
	TruckProducer         string    `gorm:"column:truck_producer"`
	TrailerUUID           uuid.UUID `gorm:"column:trailer_uuid"`
	TrailerNumber         string    `gorm:"column:trailer_number"`
	TrailerProducer       string    `gorm:"column:trailer_producer"`
	StatusUUID            string    `gorm:"column:status_uuid"`
	StatusName            string    `gorm:"column:status_name"`
	RouteUUID             uuid.UUID `gorm:"column:route_uuid"`
	FromName              string    `gorm:"column:from_name"`
	FromAddress           string    `gorm:"column:from_address"`
	FromCompany           string    `gorm:"column:from_company"`
	ToName                string    `gorm:"column:to_name"`
	ToAddress             string    `gorm:"column:to_address"`
	ToCompany             string    `gorm:"column:to_company"`
	NomenclatureUUID      uuid.UUID `gorm:"column:nomenclature_uuid"`
	NomenclatureName      string    `gorm:"column:nomenclature_name"`
	SumCustomer           float64   `gorm:"column:sum_customer"`
	SumCarrier            float64   `gorm:"column:sum_carrier"`
	PriceCarrierOriginal  float64   `gorm:"column:price_carrier_original"`
	PriceCarrier          float64   `gorm:"column:price_carrier"`
	PriceCustomerOriginal float64   `gorm:"column:price_customer_original"`
	PriceCustomer         float64   `gorm:"column:price_customer"`
	ShortageLimit         float64   `gorm:"column:shortage_limit"`
	ShortageOkeiUUID      uuid.UUID `gorm:"column:shortage_okei_uuid"`
	ShortageOkeiName      string    `gorm:"column:shortage_okei_name"`
	ShortageCost          float64   `gorm:"column:shortage_cost"`
	ShortageAmount        float64   `gorm:"column:shortage_amount"`
	ShortageAmountToHold  float64   `gorm:"column:shortage_amount_to_hold"`
	ShortageOverLimit     float64   `gorm:"column:shortage_over_limit"`
	TTNNumber             string    `gorm:"column:ttn_number"`
	Reserv                bool      `gorm:"column:reserv"`
	RegisterUUID          uuid.UUID `gorm:"column:register_uuid"`
	RegisterNumber        string    `gorm:"column:register_number"`
	RegisterDate          int64     `gorm:"column:register_date"`
	AppUser               string    `gorm:"column:app_user"`
	ScanMistake           string    `gorm:"column:scan_mistake"`
	AuthorUUID            uuid.UUID `gorm:"column:author_uuid"`
	AuthorName            string    `gorm:"column:author_name"`
	CustomerName          string    `gorm:"column:customer_name"`
	Amount                float64   `gorm:"column:amount"`
	Payment               float64   `gorm:"column:payment"`
	UpdatedAt             int64     `gorm:"column:updated_at"`
	CreatedAt             int64     `gorm:"column:created_at"`
	DeletedAt             int64     `gorm:"column:deleted_at"`
	CustomerHoldingUUID   uuid.UUID `gorm:"column:customer_holding_uuid"`
}

// Таблица/вьюха
func (VNeedRouteSheetAll) TableName() string {
	return "v_need_route_sheet_all"
}
