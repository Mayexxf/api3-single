package update

import (
	"api-api3-single/internal/delivery/response"
	"api-api3-single/internal/repository/app_version"
	"api-api3-single/internal/repository/user"
	"go/types"
)

func mapAppInfoResponse(vAppUser user.VAppGenUser, appVersions []app_version.DictAppVersion) response.Default[AppInfoResponse, *types.Nil] {
	air := AppInfoResponse{
		UpdateAppInfo: AppInfo{
			User:    mapAppUserFromVAppUser(vAppUser),
			Version: mapAppVersionsFromDictAppVersions(appVersions),
		},
	}
	return response.Default[AppInfoResponse, *types.Nil]{Data: air}
}

func mapAppUserFromVAppUser(vAppUser user.VAppGenUser) AppUser {
	return AppUser{
		Name:             vAppUser.UserName,
		Role:             vAppUser.Role,
		UUID:             vAppUser.UUID,
		Phone:            vAppUser.PhoneSMS,
		CounterpartyName: vAppUser.CounterpartyNameFull,
		Email:            vAppUser.Email,
		Birthday:         vAppUser.Birthday,
		ReservStatus:     vAppUser.ReservStatus,
		HoldingUUID:      vAppUser.HoldingUUID,
		PollUUID:         vAppUser.PollUUID,
		Login:            vAppUser.Login,
		BannerUUID:       vAppUser.BannerUUID,
	}
}

func mapAppVersionsFromDictAppVersions(versions []app_version.DictAppVersion) []AppVersions {
	responseVersions := make([]AppVersions, len(versions))
	for i, v := range versions {
		responseVersions[i] = AppVersions{
			OS:       v.OS,
			Actual:   v.Actual,
			Critical: v.Critical,
		}
	}
	return responseVersions
}
