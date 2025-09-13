package delivery

import (
	"api-api3-single/internal/delivery/handler/app/banner"
	"api-api3-single/internal/delivery/handler/app/document"
	"api-api3-single/internal/delivery/handler/app/individual"
	"api-api3-single/internal/delivery/handler/app/landing"
	"api-api3-single/internal/delivery/handler/app/need"
	"api-api3-single/internal/delivery/handler/app/pool"
	"api-api3-single/internal/delivery/handler/app/update"
	"api-api3-single/internal/delivery/handler/app/vehicle"
	"api-api3-single/internal/delivery/middleware"

	"github.com/labstack/echo/v4"
)

type Router struct {
	e        *echo.Echo
	handlers RouterConfig
}

type RouterConfig struct {
	Update     update.Handler
	Need       need.Handler
	Document   document.Handler
	Individual individual.Handler
	Pool       pool.Handler
	Banner     banner.Handler
	Vehicle    vehicle.Handler
	Landing    landing.Handler
}

func NewRouter(config RouterConfig) *Router {
	ec := echo.New()
	ec.Validator = NewTranslateValidator()
	ec.HTTPErrorHandler = ErrorHandler()
	return &Router{
		e:        ec,
		handlers: config,
	}
}

func (r *Router) Start() error {
	r.addRoutes()
	return r.e.Start(":8443")
}

func (r *Router) addRoutes() {
	userMiddleware := middleware.NewUser()
	app := r.e.Group("/app")
	//update
	app.POST("/v1/update-app-info", r.handlers.Update.AppInfo, userMiddleware.Process)
	//need v1
	app.POST("/v1/get-need-info", r.handlers.Need.GetInfo, userMiddleware.Process)
	app.POST("/v1/need-counterparty-private", r.handlers.Need.GetCounterpartyPrivate, userMiddleware.Process)
	app.POST("/v1/need-view", r.handlers.Need.View)
	app.GET("/v1/need-destination/:uuid", r.handlers.Need.DestinationShow)
	app.POST("/v1/shipping-register-journal/:uuid", r.handlers.Need.ShippingRegisterJournal) //TODO api2
	app.POST("/v1/route-sheet/:uuid", r.handlers.Need.RouteSheet)                            //TODO api2
	app.POST("/v1/need-like", r.handlers.Need.NeedLike)                                      //TODO api2
	//need v2
	app.POST("/v2/route-sheet", r.handlers.Need.RouteSheetV2)                                           //TODO api2
	app.POST("/v2/need-by-dates", r.handlers.Need.NeedByDates)                                          //TODO api2
	app.POST("/v2/need-route-sheet-all", r.handlers.Need.NeedRouteSheetAll)                             //TODO api2
	app.POST("/v2/get-route-sheet-info", r.handlers.Need.GetRouteSheetInfo)                             //TODO html //TODO api2
	app.POST("/v2/get-route-info-for-map", r.handlers.Need.GetRouteInfoForMap)                          //TODO html //TODO api2
	app.POST("/v2/get-route-sheet-shortage-info", r.handlers.Need.GetRouteShortageInfo)                 //TODO html //TODO api2
	app.POST("/v2/need-counterparty-period", r.handlers.Need.NeedCounterPartyPeriod)                    //TODO api2
	app.POST("/get-mutual-settlement-carrier", r.handlers.Need.GetMutualSettlementCarrier)              //TODO api2
	app.POST("/get-mutual-settlement-detail-carrier", r.handlers.Need.GetMutualSettlementDetailCarrier) //TODO api2
	//document v1
	app.GET("/v1/document-shortages", r.handlers.Document.DocumentShortage, userMiddleware.Process)
	app.POST("/v1/search-customer-from-act", r.handlers.Document.SearchCustomerFromAct, userMiddleware.Process)
	app.POST("/v1/search-customer-from-contract-add", r.handlers.Document.SearchCustomerFromContractAdd, userMiddleware.Process)
	app.POST("/v1/search-customer-from-contract", r.handlers.Document.SearchCustomerFromContract, userMiddleware.Process)
	app.POST("/v1/search-holding-from-document-carrier", r.handlers.Document.SearchContractFromDocumentCarrier, userMiddleware.Process)
	app.POST("/v1/search-customer", r.handlers.Document.SearchCustomer, userMiddleware.Process)
	app.POST("/v1/search-carrier", r.handlers.Document.SearchCarrier, userMiddleware.Process)
	app.POST("/v1/search-destination", r.handlers.Document.SearchDestination, userMiddleware.Process)
	app.POST("/v1/search-contracts", r.handlers.Document.SearchContracts, userMiddleware.Process)
	app.POST("/v1/search-nomenclature", r.handlers.Document.SearchNomenclature, userMiddleware.Process)
	app.POST("/v1/search-okeis", r.handlers.Document.SearchOkei, userMiddleware.Process)
	app.POST("/v1/search-units", r.handlers.Document.SearchUnits, userMiddleware.Process)
	app.GET("/v1/scan-docs", r.handlers.Document.ScanDocs, userMiddleware.Process)
	//document v2
	app.POST("/v2/get-contract-status", r.handlers.Document.GetContractStatus)           //TODO api2 //TODO
	app.POST("/v2/get-act-carrier", r.handlers.Document.GetActCarrier)                   //TODO api2 //TODO
	app.POST("/v2/get-contract-add-carrier", r.handlers.Document.GetContractAddCarrier)  //TODO api2 //TODO
	app.POST("/v2/get-contract-carrier", r.handlers.Document.GetContractCarrier)         //TODO api2 //TODO
	app.POST("/v2/get-payment-carrier", r.handlers.Document.GetPaymentCarrier)           //TODO api2 //TODO
	app.POST("/get-payment-detail-carrier", r.handlers.Document.GetPaymentDetailCarrier) //TODO api2 //TODO
	//individual /v1
	app.GET("/v1/individuals/vehicles", r.handlers.Individual.VehicleByIndividual, userMiddleware.Process)
	app.POST("/v1/individual-inn", r.handlers.Individual.FIOByInn)
	//individual /v2
	app.POST("/v2/driver", r.handlers.Individual.Driver) //TODO
	//pool
	app.POST("/v1/polls-result", r.handlers.Pool.Result) //TODO
	//banner
	app.POST("/v1/banners", r.handlers.Banner.View)          //TODO
	app.POST("/v1/banners-viewed", r.handlers.Banner.Viewed) //TODO api2
	//vehicle
	app.POST("/v2/vehicle", r.handlers.Vehicle.View) //TODO api2

	//@POST ("api2/app/v2/get-route-sheet-info")
	//@POST ("api2/app/v2/get-route-info-for-map")
	//@POST ("api2/app/v2/get-route-sheet-shortage-info")
	//@POST ("api2/app/v1/need-like")
	//@POST ("api2/app/v2/get-contract-status")
	//@POST ("api2/app/v2/Need-counterparty-period")
	//@POST ("api2/app/v2/get-act-carrier")
	//@POST ("api2/app/v2/get-contract-add-carrier")
	//@POST ("api2/app/v2/get-contract-carrier")
	//@POST ("api2/app/v2/get-payment-carrier")
	//@POST ("api2/app/v2/get-mutual-settlement-carrier")
	//@POST ("api2/app/v2/get-mutual-settlement-detail-carrier")
	//@POST ("api2/app/v2/get-payment-detail-carrier")

	rest := r.e.Group("/rest")
	rest.POST("/call-back", r.handlers.Landing.CallBack)              //TODO
	rest.GET("/landing/applications", r.handlers.Landing.LandingData) //TODO
	rest.GET("/landing/statistic", r.handlers.Landing.GetStatistic)   //TODO
}
