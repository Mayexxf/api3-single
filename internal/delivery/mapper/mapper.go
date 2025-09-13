package mapper

import (
	"api-api3-single/internal/delivery/response"
	"api-api3-single/internal/entity"
)

func MapVehiclesByIndividualResponseFormEntity(entity []entity.Vehicles) []response.VehiclesByIndividual {
	data := make([]response.VehiclesByIndividual, len(entity))
	for i, v := range entity {
		data[i] = response.VehiclesByIndividual{
			VehicleUUID:   v.VehicleUUID,
			VehicleNumber: v.VehicleNumber,
			VehicleType:   v.VehicleType,
		}
	}

	return data
}
