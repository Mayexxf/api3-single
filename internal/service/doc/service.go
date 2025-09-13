package doc

import (
	"api-api3-single/internal/delivery/response"
	"api-api3-single/internal/model"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Константы типов документов
const (
	TypeAct                    = "348a58b5-df53-11e9-80c8-00155d1e1505"
	TypeTypeContractAdd        = "4a4470ca-a222-11eb-80de-00155d1e150e"
	TypeInn                    = "1287e591-38eb-11ea-80c9-00155d1e1505"
	TypeTransportWaybill       = "8dffb9d0-7ea6-11ea-80d3-00155d1e150e"
	TypeBankRequisites         = "1287e594-38eb-11ea-80c9-00155d1e1505"
	TypeSupplementaryAgreement = "809a6141-5f8c-11ea-80ce-00155d1e1505"
	TypePassport               = "6af02030-e33e-11e9-80c8-00155d1e1505"
	TypeDriverLicense          = "c2773e41-ca4e-11e9-80c8-00155d1e1505"
	TypeSts                    = "c2773e47-ca4e-11e9-80c8-00155d1e1505"
	TypeCarriageContract       = "c2773e42-ca4e-11e9-80c8-00155d1e1505"
	TypeSelfie                 = "6b27031d-7090-11eb-80da-00155d1e150e"
	TypeOutgoingPaymentOrder   = "bc63a0b8-b477-11eb-80d2-00155d3b3502"
	TypeIncomingPaymentOrder   = "bc63a0bc-b477-11eb-80d2-00155d3b3502"
	TypeDebitOffset            = "bc63a0b9-b477-11eb-80d2-00155d3b3502"
	TypeAccountCashOrder       = "bc63a0ba-b477-11eb-80d2-00155d3b3502"
	TypeReceiptCashOrder       = "bc63a0bb-b477-11eb-80d2-00155d3b3502"
)

// Константы ролей пользователей
const (
	RoleCarrier  = 20
	RoleDriver   = 30
	RoleCustomer = 40
	RoleTek      = 50
	RoleTekNew   = 60
)

type VAppGenUserRepository interface {
	GetByUUID(uuid uuid.UUID) (*model.VappGenUser, error)
}

type Service struct {
	logger                *zap.Logger
	vAppGenUserRepository VAppGenUserRepository
}

func New(logger *zap.Logger, vAppGenUserRepository VAppGenUserRepository) *Service {
	return &Service{logger: logger, vAppGenUserRepository: vAppGenUserRepository}
}

func (r *Service) GetByUserUUID(userUUID uuid.UUID) ([]response.Doc, error) {
	var docs []response.Doc

	vAppGenUser, err := r.vAppGenUserRepository.GetByUUID(userUUID)
	if err != nil {
		return nil, err
	}

	switch vAppGenUser.Role {
	case RoleCarrier:
		innStatusUUID := vAppGenUser.InnStatusUUID.String()
		paspStatusUUID := vAppGenUser.PaspStatusUUID.String()
		brStatusUUID := vAppGenUser.BrStatusUUID.String()
		vuStatusUUID := vAppGenUser.VuStatusUUID.String()
		docs = []response.Doc{
			{
				Name:      "ИНН",
				Type:      TypeInn,
				Status:    &innStatusUUID,
				Comment:   "",
				PageCount: 1,
				Icon:      "",
			},
			{
				Name:      "Паспорт",
				Type:      TypePassport,
				Status:    &paspStatusUUID,
				Comment:   "",
				PageCount: 2,
				Icon:      "",
			},
			{
				Name:      "Банк. реквизиты",
				Type:      TypeBankRequisites,
				Status:    &brStatusUUID,
				Comment:   "",
				PageCount: 1,
				Icon:      "",
			},
			{
				Name:      "ВУ",
				Type:      TypeDriverLicense,
				Status:    &vuStatusUUID,
				Comment:   "если вы являетесь водителем",
				PageCount: 2,
				Icon:      "",
			},
			{
				Name:      "Фотография лица",
				Type:      TypeSelfie,
				Status:    nil,
				Comment:   "для подтверждения личности",
				PageCount: 1,
				Icon:      "",
			},
		}

	case RoleDriver:
		paspStatusUUID := vAppGenUser.PaspStatusUUID.String()
		vuStatusUUID := vAppGenUser.VuStatusUUID.String()
		selfLifeStatusUUID := vAppGenUser.SelfieStatusUUID.String()
		docs = []response.Doc{
			{
				Name:      "Паспорт",
				Type:      TypePassport,
				Status:    &paspStatusUUID,
				Comment:   "",
				PageCount: 2,
				Icon:      "",
			},
			{
				Name:      "ВУ",
				Type:      TypeDriverLicense,
				Status:    &vuStatusUUID,
				Comment:   "",
				PageCount: 2,
				Icon:      "",
			},
			{
				Name:      "Фотография лица",
				Type:      TypeSelfie,
				Status:    &selfLifeStatusUUID,
				Comment:   "для подтверждения личности",
				PageCount: 1,
				Icon:      "",
			},
		}
	}

	return docs, nil
}
