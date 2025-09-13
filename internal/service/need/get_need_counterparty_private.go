package need

func (r Service) GetNeedCounterpartyPrivate(needUUID string) ([]map[string]interface{}, error) {
	return r.vNeedRepo.GetNeedCounterpartyPrivate(needUUID)
}
