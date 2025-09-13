package app

import (
	"api-api3-single/internal/delivery"
	"api-api3-single/internal/delivery/handler/app/banner"
	"api-api3-single/internal/delivery/handler/app/document"
	"api-api3-single/internal/delivery/handler/app/individual"
	"api-api3-single/internal/delivery/handler/app/landing"
	"api-api3-single/internal/delivery/handler/app/need"
	"api-api3-single/internal/delivery/handler/app/pool"
	"api-api3-single/internal/delivery/handler/app/update"
	"api-api3-single/internal/repository/app_version"
	counterpartyRepo "api-api3-single/internal/repository/counterparty"
	"api-api3-single/internal/repository/destination"
	dictRepo "api-api3-single/internal/repository/dict"
	docRepo "api-api3-single/internal/repository/doc"
	documentRepo "api-api3-single/internal/repository/document"
	individualRepo "api-api3-single/internal/repository/individual"
	needRepo "api-api3-single/internal/repository/need"
	sheetRepo "api-api3-single/internal/repository/need_route_sheet_all"
	viewNeedRepo "api-api3-single/internal/repository/need_view"
	"api-api3-single/internal/repository/nomenclature"
	"api-api3-single/internal/repository/okei"
	unitRepo "api-api3-single/internal/repository/unit"
	userRepo "api-api3-single/internal/repository/user"
	dictService "api-api3-single/internal/service/dict"
	docService "api-api3-single/internal/service/doc"
	documentService "api-api3-single/internal/service/document"
	viewNeedService "api-api3-single/internal/service/need_view"

	"api-api3-single/internal/repository/need_destination"
	"api-api3-single/internal/service/dadata"
	individualService "api-api3-single/internal/service/individual"
	needService "api-api3-single/internal/service/need"
	userService "api-api3-single/internal/service/user"

	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/pflag"
	"go.uber.org/dig"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

const (
	pgMaxIdleConns    = 5
	pgMaxOpenConns    = 5
	pgConnMaxIdleTime = 5 * time.Minute
	pgConnMaxLifetime = 30 * time.Minute
)

func InitContainer() (*dig.Container, error) {
	c := dig.New()

	if err := c.Provide(func() (*Config, error) {
		var configPath string
		fs := pflag.NewFlagSet(os.Args[0], pflag.ExitOnError)
		fs.StringVar(&configPath, "config", "config.yaml", "Path to file configuration")
		if err := fs.Parse(os.Args); err != nil {
			if errors.Is(err, pflag.ErrHelp) {
				fs.Usage()
				return nil, err
			}

			return nil, err
		}

		return ParseConfig(configPath)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(cfg *Config) *zap.Logger {
		loggingLevel := zap.NewAtomicLevelAt(zapcore.ErrorLevel)
		loggingConfig := zap.NewProductionConfig()
		loggingConfig.Level = loggingLevel
		loggingConfig.EncoderConfig.EncodeTime = zapcore.RFC3339TimeEncoder
		logger := zap.Must(loggingConfig.Build())
		logger = logger.With(zap.String("version", "dev"))

		return logger
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(cfg *Config) (*gorm.DB, error) {
		return gormWithConfig(cfg.Managed.Postgres), nil
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) needRepo.Repository { return needRepo.NewVNeed(db) }); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) okei.Okei { return okei.NewOkei(db) }); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) unitRepo.Unit { return unitRepo.NewUnit(db) }); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) counterpartyRepo.Counterparty { return counterpartyRepo.New(db) }); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) sheetRepo.Repository { return sheetRepo.NewNeedRouteSheetAll(db) }); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) nomenclature.Nomenclature { return nomenclature.NewNomenclature(db) }); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB, logger *zap.Logger) app_version.Repository {
		return app_version.New(logger, db)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) destination.Destination {
		return destination.NewDestination(db)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) viewNeedRepo.Repository {
		return viewNeedRepo.NewNeedView(db)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) individualRepo.Individual {
		return individualRepo.NewIndividual(db)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) need_destination.Repository {
		return need_destination.NewNeedDestination(db)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB, logger *zap.Logger) userRepo.Repository {
		return userRepo.New(logger, db)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) documentRepo.Document {
		return documentRepo.NewDocument(db)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) dictRepo.NeedDocumentFin {
		return dictRepo.NewNeedDocumentFin(db)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB) *docRepo.VAppUser {
		return docRepo.NewVAppUser(db)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(db *gorm.DB, logger *zap.Logger) documentRepo.Repository {
		return documentRepo.NewGenDocumentShortage(db, logger)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(logger *zap.Logger, repoUser userRepo.Repository, repoAppVersion app_version.Repository) userService.Service {
		return userService.New(logger, repoUser, repoAppVersion)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(logger *zap.Logger, doc *docRepo.VAppUser) *docService.Service {
		return docService.New(logger, doc)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(needViewRepository viewNeedRepo.Repository, logger *zap.Logger, destination need_destination.Repository) viewNeedService.Service {
		return viewNeedService.NewService(logger, needViewRepository, &destination)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(logger *zap.Logger, docRepo documentRepo.Repository) documentService.Service {
		return documentService.NewService(logger, docRepo)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(logger *zap.Logger,
		userRepo userRepo.Repository,
		dictRepo dictRepo.NeedDocumentFin,
		repository documentRepo.Document,
		counterparty counterpartyRepo.Counterparty,
		destination destination.Destination,
		nomenclature nomenclature.Nomenclature,
		okei okei.Okei,
		unitRepo unitRepo.Unit) dictService.NeedDocumentFin {
		return dictService.NewNeedDocumentFin(logger, userRepo, dictRepo, repository, counterparty, destination, nomenclature, okei, unitRepo)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(needRepository needRepo.Repository, logger *zap.Logger, sheetRepo sheetRepo.Repository) needService.Service {
		return needService.NewService(logger, needRepository, sheetRepo)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(cfg *Config) dadata.Service {
		return dadata.New(cfg.Dadata.Secret, cfg.Dadata.Token)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(data dadata.Service, individual individualRepo.Individual) individualService.Service {
		return individualService.New(data, individual)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(userService userService.Service) update.Handler {
		return update.New(userService)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(needService needService.Service, viewNeedService viewNeedService.Service) need.Handler {
		return need.New(needService, viewNeedService)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(documentService documentService.Service, dictNeedDocFin dictService.NeedDocumentFin, docService *docService.Service) document.Handler {
		return document.New(documentService, dictNeedDocFin, docService)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func(individualService individualService.Service) individual.Handler {
		return individual.New(individualService)
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func() pool.Handler {
		return pool.New()
	}); err != nil {
		return nil, err
	}

	if err := c.Provide(func() banner.Handler {
		return banner.New()
	}); err != nil {
		return nil, err
	}

	//if err := c.Provide(func(vehicleService vehicle.Service) vehicle.Handler {
	//	return vehicle.New(vehicleService)
	//}); err != nil {
	//	return nil, err
	//}

	if err := c.Provide(func() landing.Handler {
		return landing.New()
	}); err != nil {
		return nil, err
	}
	if err := c.Provide(func(
		update update.Handler,
		need need.Handler,
		document document.Handler,
		individual individual.Handler,
		pool pool.Handler,
		banner banner.Handler,
	) *delivery.Router {
		return delivery.NewRouter(
			delivery.RouterConfig{
				Update:     update,
				Need:       need,
				Document:   document,
				Individual: individual,
				Pool:       pool,
				Banner:     banner,
			})
	}); err != nil {
		return nil, err
	}

	return c, nil
}

func gormWithConfig(cfg Database) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s target_session_attrs=read-write TimeZone=Europe/Moscow",
		cfg.Host,
		cfg.User,
		cfg.Password,
		cfg.Name,
		cfg.Port,
	)

	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: false,
		},
	})

	if err != nil {
		return nil
	}

	sqlDB, err := db.DB()

	if err != nil {
		return nil
	}

	sqlDB.SetMaxIdleConns(pgMaxIdleConns)
	sqlDB.SetMaxOpenConns(pgMaxOpenConns)
	sqlDB.SetConnMaxIdleTime(pgConnMaxIdleTime)
	sqlDB.SetConnMaxLifetime(pgConnMaxLifetime)

	return db
}
