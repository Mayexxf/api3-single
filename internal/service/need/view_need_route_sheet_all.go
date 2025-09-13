package need

import (
	"api-api3-single/internal/delivery/handler/app/need"
	"api-api3-single/internal/model"
	"bytes"
	"embed"
	"github.com/google/uuid"
	"html/template"
	"io/fs"

	"go.uber.org/zap"
)

type RouteSheetInfo struct {
	View     interface{} `json:"view,omitempty"`
	Type     interface{} `json:"type"`
	TypeName interface{} `json:"type_name"`
}

var vNeedRouteSheetAll embed.FS

func (r Service) GetRouteSheetInfoAll(post need.GetNeedInfoRequest) (interface{}, error) {
	var routeSheetInfo RouteSheetInfo

	parseUUID, err := uuid.Parse(post.UUID)

	modelRouteSheet, err := r.vNeedRouteSheetRepo.GetNeedRouteSheetAll(parseUUID)
	if err != nil {
		return nil, err
	}

	data := struct {
		Model    model.VNeedRouteSheetAll `json:"model"`
		Document interface{}              `json:"document"`
	}{
		Model: modelRouteSheet,
	}

	if modelRouteSheet != (model.VNeedRouteSheetAll{}) {
		if modelRouteSheet.StatusUUID == need.STATUS_CLOSED {
			documentRouteSheet, err := r.vNeedRouteSheetRepo.GetRouteSheetInfo(post)
			if err != nil {
				return nil, err
			}

			data.Document = documentRouteSheet
			data.Model = modelRouteSheet

			htmlStr, err := RenderTemplate(vNeedRouteSheetAll, "view_need_route_sheet_all.html", data)
			if err != nil {
				r.logger.Error("failed render view_need_route_sheet_all", zap.Error(err))
				return nil, err
			}

			routeSheetInfo.View = &htmlStr
			routeSheetInfo.TypeName = "Завершенный рейс"
			routeSheetInfo.Type = 4
			return data, err
		}
	}
	return nil, nil
}

func RenderTemplate(fsys fs.FS, file string, data interface{}) (string, error) {
	tmpl, err := template.ParseFS(fsys, file)
	if err != nil {
		return "failed parse", err
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return "failed Execute", err
	}

	return buf.String(), nil
}
