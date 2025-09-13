package document

import "go.uber.org/zap"

type GenDocumentShortage interface {
	GetDocumentShortage(contractUUID string, nomenclatureUUID string, transportationTypeUUID string) (map[string]interface{}, error)
}
type Service struct {
	logger         *zap.Logger
	genDocShortage GenDocumentShortage
}

func NewService(logger *zap.Logger, genDocShortage GenDocumentShortage) Service {
	return Service{logger: logger, genDocShortage: genDocShortage}
}

func (r Service) GetDocumentShortageService(contractUUID string, nomenclatureUUID string, transportationTypeUUID string) (map[string]interface{}, error) {
	return r.genDocShortage.GetDocumentShortage(contractUUID, nomenclatureUUID, transportationTypeUUID)
}
