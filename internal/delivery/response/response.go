package response

import "go/types"

type Default[T any, M any] struct {
	Data    T       `json:"data"`
	Meta    M       `json:"meta"`
	Message *string `json:"message"`
	Error   *string `json:"error"`
}

type EchoHttpError[T any, M any] struct {
	Data    T           `json:"data"`
	Meta    M           `json:"meta"`
	Message interface{} `json:"message"`
	Error   string      `json:"error"`
}

func NewDefault[D any, M any](data D, meta M, message string, error string) Default[D, M] {
	resp := Default[D, M]{Data: data}
	if message != "" {
		resp.Message = &message
	}
	if error != "" {
		resp.Error = &error
	}
	resp.Meta = meta
	return resp
}

func NewError(message string) *Default[*types.Nil, *types.Nil] {
	return &Default[*types.Nil, *types.Nil]{Message: &message}
}

func NewEchoError(message interface{}, err string) *EchoHttpError[*types.Nil, *types.Nil] {
	return &EchoHttpError[*types.Nil, *types.Nil]{Message: message, Error: err}
}
