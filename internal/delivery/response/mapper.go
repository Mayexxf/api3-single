package response

import (
	"api-api3-single/internal/model"
)

func MapNeedDestinationShowFromModelNeedDestination(model *model.NeedDestination) *NeedDestinationShow {
	return &NeedDestinationShow{
		UUID:          model.UUID,
		Name:          model.Name,
		Address:       model.Address,
		Lat:           model.Lat,
		Lon:           model.Lon,
		RegionUUID:    model.RegionUUID,
		AddressShort:  model.AddressShort,
		NameWork:      model.NameWork,
		NameBuh:       model.NameBuh,
		RegionSubUUID: model.RegionSubUUID,
		Company:       model.Company,
		HoursFrom:     model.HoursFrom,
		HoursTo:       model.HoursTo,
	}
}
