package individual

import (
	"api-api3-single/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Individual struct {
	db *gorm.DB
}

func NewIndividual(db *gorm.DB) Individual {
	return Individual{db: db}
}

func (r Individual) VehiclesByUUIDRepo(individualUUID uuid.UUID) ([]entity.Vehicles, error) {
	var vehicles []entity.Vehicles
	return vehicles, r.db.
		Table("dict_individual_by_vehicle").
		Select(`
					dict_individual_by_vehicle.vehicle_uuid as vehicle_uuid,
					dict_vehicle.number as vehicle_number, 
					dict_vehicle_types.name as vehicle_type
		`).
		Joins("JOIN dict_vehicle ON dict_individual_by_vehicle.vehicle_uuid = dict_vehicle.uuid").
		Joins("JOIN dict_vehicle_types ON dict_vehicle.type_uuid = dict_vehicle_types.uuid").
		Where("dict_individual_by_vehicle.individual_uuid = ?", individualUUID).
		Order("vehicle_type ASC, vehicle_number ASC\n\n").
		Scan(&vehicles).
		Error
}
