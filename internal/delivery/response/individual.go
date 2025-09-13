package response

import "github.com/google/uuid"

type VehiclesByIndividual struct {
	VehicleUUID   uuid.UUID `json:"vehicle_uuid"`
	VehicleNumber string    `json:"vehicle_number"`
	VehicleType   string    `json:"vehicle_type"`
}
