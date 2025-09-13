package dto

import "github.com/google/uuid"

type AuthUser struct {
	UserUUID    uuid.UUID
	HoldingUUID uuid.UUID
	Role        uint32
}
