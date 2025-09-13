package individual

type FIOByInnRequest struct {
	Inn string `json:"inn" validate:"required"`
}
