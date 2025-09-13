package need_view

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"strconv"
	"time"

	"go.uber.org/zap"
)

var needViewHTML embed.FS

func (r Service) Handle(needUUID string, role int) (map[string]interface{}, error) {
	managers, err := r.viewNeedRepo.GetNeedManagerByNeed(needUUID)
	if err != nil {
		return map[string]interface{}{}, err
	}

	need, err := r.viewNeedRepo.GetNeed(needUUID)
	if err != nil {
		return map[string]interface{}{}, err
	}

	vNeed, err := r.viewNeedRepo.GetVNeed(needUUID)
	if err != nil {
		return map[string]interface{}{}, err
	}

	if need.Polyline != "" {
		nameOrg := vNeed.HoldingName
		if role == 50 {
			nameOrg = vNeed.OrganisationName
		}
		dateBegin := unixToDateString(vNeed.DateBegin)
		dateEnd := unixToDateString(vNeed.DateEnd)

		vehicleCount := ""
		if vNeed.VehicleCount != nil {
			vehicleCount = pluralizeVehicle(*vNeed.VehicleCount)
		}

		cargoCostStr := "-"
		if vNeed.CargoCost != nil && *vNeed.CargoCost != 0 {
			if vNeed.CargoCost != nil {
				cargoCostStr = fmt.Sprintf("%v руб/кг", *vNeed.CargoCost)
			}
		}

		shortageL := "-"
		if vNeed.ShortageLimit != nil && *vNeed.ShortageLimit != 0 {
			shortageL = fmt.Sprintf("%v %s", *vNeed.ShortageLimit, vNeed.ShortageOkeiName)
		}

		methodLoading := "-"
		if vNeed.MethodLoading != "" {
			methodLoading = vNeed.MethodLoading
		}
		methodUnloading := "-"
		if vNeed.MethodUnloading != "" {
			methodUnloading = vNeed.MethodUnloading
		}

		vNeed.NameOrg = nameOrg
		vNeed.DateBeginStr = dateBegin
		vNeed.DateEndStr = dateEnd
		vNeed.VehicleCountStr = vehicleCount
		vNeed.CargoCostStr = cargoCostStr
		vNeed.ShortageL = shortageL
		vNeed.MethodLoadingFormat = methodLoading
		vNeed.MethodUnloadingFormat = methodUnloading

		tmpl, errTmpl := template.ParseFS(needViewHTML, "need_view.html")
		if errTmpl != nil {
			r.logger.Error("template parse failed", zap.Error(err))
			return map[string]interface{}{}, err
		}

		var buf bytes.Buffer
		errTmpl = tmpl.Execute(&buf, vNeed)
		if errTmpl != nil {
			r.logger.Error("template execute failed", zap.Error(err))
			return map[string]interface{}{}, err
		}

		htmlStr := buf.String()
		need.Description = &htmlStr
		need.OrganisationName = &vNeed.OrganisationName
		need.CounterpartyName = &vNeed.CounterpartyName
	}

	return map[string]interface{}{
		"managers": managers,
		"need":     need,
	}, nil
}
func unixToDateString(unixTime int64) string {
	t := time.Unix(unixTime, 0).UTC()
	return t.Format("02.01") // Формат "день.месяц"
}

func pluralizeVehicle(count int) string {
	if count == 0 {
		return "-"
	}

	// Определяем окончание
	var suffix string
	if count%10 == 1 && count%100 != 11 {
		suffix = "а"
	} else if count%10 >= 2 && count%10 <= 4 && (count%100 < 10 || count%100 >= 20) {
		suffix = "ы"
	} else {
		suffix = ""
	}

	return strconv.Itoa(count) + " машин" + suffix
}
