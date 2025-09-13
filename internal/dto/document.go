package dto

type SearchCustomerFromActRequest struct {
	Customer         []string `json:"customer"`
	Page             int      `json:"page"`
	PerPage          int      `json:"per_page"`
	Search           string   `json:"search"`
	OrganisationUUID string   `json:"organisation_uuid"`
	CounterpartyUUID string   `json:"counterparty_uuid"`
	Service          int      `json:"service"`
	NomenclatureUUID string   `json:"nomenclature_uuid"`
}
