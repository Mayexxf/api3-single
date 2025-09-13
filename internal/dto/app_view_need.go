package dto

type AppNeedViewManager struct {
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Icon     string `json:"icon"`
	IconUUID string `json:"icon_uuid"`
}

type AppNeedViewNeed struct {
	OnlyLike         bool    `json:"only_like"`
	WithoutTrailer   bool    `json:"without_trailer"`
	Polyline         string  `json:"polyline"`
	Description      *string `json:"description"`
	OrganisationName *string `json:"organisation_name"`
	CounterpartyName *string `json:"counterparty_name"`
}

type AppNeedViewVNeed struct {
	OrganisationName    string   `json:"organisation_name"`
	CounterpartyName    string   `json:"counterparty_name"`
	HoldingName         string   `json:"holding_name"`
	DateBegin           int64    `json:"date_begin"`
	DateEnd             int64    `json:"date_end"`
	VolumePlan          *float64 `json:"volume_plan,omitempty"`
	VehicleCount        *int     `json:"vehicle_count,omitempty"`
	FromAddress         string   `json:"from_address"`
	FromCompany         string   `json:"from_company"`
	ToAddress           string   `json:"to_address"`
	ToCompany           string   `json:"to_company"`
	NomenclatureName    string   `json:"nomenclature_name,omitempty"`
	Comment             string   `json:"comment,omitempty"`
	VehicleComment      string   `json:"vehicle_comment,omitempty"`
	VehicleRestrictions string   `json:"vehicle_restrictions,omitempty"`
	ShortageLimit       *float64 `json:"shortage_limit,omitempty"`
	ShortageOkeiName    string   `json:"shortage_okei_name,omitempty"`
	CargoCost           *float64 `json:"cargo_cost,omitempty"`
	MethodLoading       string   `json:"method_loading,omitempty"`
	MethodUnloading     string   `json:"method_unloading,omitempty"`
	Prepayment          string   `json:"prepayment,omitempty"`
	Downtime            *string  `json:"downtime,omitempty"`

	NameOrg               string `json:"name_org"`
	DateBeginStr          string `json:"date_begin_str"`
	DateEndStr            string `json:"date_end_str"`
	VehicleCountStr       string `json:"vehicle_count_str"`
	CargoCostStr          string `json:"cargo_cost_str"`
	ShortageL             string `json:"shortage_l"`
	MethodLoadingFormat   string `json:"method_loading_form"`
	MethodUnloadingFormat string `json:"method_unloading_form"`
}
