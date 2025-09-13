package entity

import "github.com/google/uuid"

type Vehicles struct {
	VehicleUUID   uuid.UUID `json:"vehicle_uuid"`
	VehicleNumber string    `json:"vehicle_number"`
	VehicleType   string    `json:"vehicle_type"`
}
