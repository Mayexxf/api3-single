package need

const (
	STATUS_CLOSED = "26b8586b-b7ea-11e7-9402-bcaec5369a36"
)

type GetNeedInfoRequest struct {
	UUID             string `json:"uuid" validate:"required"`
	CounterpartyUUID string `json:"counterparty_uuid"`
}
