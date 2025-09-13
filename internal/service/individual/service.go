package individual

import (
	"api-api3-single/internal/entity"
	"api-api3-single/internal/service/dadata"
	"errors"

	"github.com/google/uuid"
)

type DadataService interface {
	FindIndividualByINN(inn string) (dadata.Suggestion, error)
}

type Repository interface {
	VehiclesByUUIDRepo(individualUUID uuid.UUID) ([]entity.Vehicles, error)
}

var (
	ErrFioEmptyByInn = errors.New("В информации о ИП не указано ФИО")
	ErrInnNotActive  = errors.New("ИНН не активен")
)

type Service struct {
	dadataService DadataService
	repository    Repository
}

func New(dadataService DadataService, repository Repository) Service {
	return Service{dadataService: dadataService, repository: repository}
}

func (r Service) FindIndividualByINN(inn string) (string, error) {
	info, err := r.dadataService.FindIndividualByINN(inn)
	if err != nil {
		return "", err
	}

	if info.Data.State.Status != "ACTIVE" {
		return "", ErrInnNotActive
	}
	if info.Data.Name.Full == "" {
		return "", ErrFioEmptyByInn
	}

	return info.Data.Name.Full, nil
}

func (r Service) VehiclesByUUID(individualUUID uuid.UUID) ([]entity.Vehicles, error) {
	return r.repository.VehiclesByUUIDRepo(individualUUID)
}
