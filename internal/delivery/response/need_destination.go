package response

import "github.com/google/uuid"

type NeedDestinationShow struct {
	UUID          uuid.UUID  `json:"uuid"`
	Name          string     `json:"name"`
	Address       string     `json:"address"`
	Lat           float64    `json:"lat"`
	Lon           float64    `json:"lon"`
	RegionUUID    *uuid.UUID `json:"region_uuid"`
	AddressShort  string     `json:"address_short"`
	NameWork      string     `json:"name_work"`
	NameBuh       string     `json:"name_buh"`
	RegionSubUUID uuid.UUID  `json:"region_sub_uuid"`
	Company       string     `json:"company"`
	HoursFrom     *int64     `json:"hours_from"`
	HoursTo       *int64     `json:"hours_to"`
}
