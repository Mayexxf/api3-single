package individual

import (
	"api-api3-single/internal/delivery/response"
	"go/types"
)

func mapFIOByInnResponse(fullName string) response.Default[string, *types.Nil] {
	return response.Default[string, *types.Nil]{Data: fullName}
}
