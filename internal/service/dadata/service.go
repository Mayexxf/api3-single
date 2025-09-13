package dadata

import (
	"errors"

	"github.com/go-resty/resty/v2"
)

const url = "https://suggestions.dadata.ru/suggestions/api/4_1/rs/"

var ErrINNNotCorrected = errors.New("введен некорректный ИНН")
var ErrINNNotActionIndividual = errors.New("введен ИНН недействующего ИП")

type Service struct {
	resty *resty.Client
}

func New(secret string, token string) Service {
	c := resty.New().
		SetHeader("Authorization", "Token "+token).
		SetHeader("X-Secret", secret)
	return Service{resty: c}
}

func (s Service) FindIndividualByINN(inn string) (Suggestion, error) {
	var response Response
	_, err := s.resty.R().
		SetBody(map[string]interface{}{
			"query": inn,
			"count": 1,
			"type":  "INDIVIDUAL",
		}).
		SetResult(&response).
		Post(url + "findById/party")
	if err != nil {
		return Suggestion{}, err
	}
	if len(response.Suggestions) == 0 {
		return Suggestion{}, ErrINNNotCorrected
	}
	return response.Suggestions[0], err
}
