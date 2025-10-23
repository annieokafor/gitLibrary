package config

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/joho/godotenv"
	"github.com/morkid/paginate"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ApiConfig interface {
	LoadEnv()
	DBConfig() *gorm.Config
	ServerAddr() string
	PaginationConfig() paginate.Config
	IsDevelopment() bool
	IsProduction() bool
	GetSentryConfig() sentry.ClientOptions
}

type apiConfig struct {
}

func (cfg *apiConfig) IsDevelopment() bool {
	return os.Getenv("APP.ENV") == "development"
}

func (cfg *apiConfig) IsProduction() bool {
	return os.Getenv("APP.ENV") == "production"
}

func (cfg *apiConfig) PaginationConfig() paginate.Config {
	return paginate.Config{
		Operator:             "",
		FieldWrapper:         "",
		ValueWrapper:         "",
		DefaultSize:          10,
		Statement:            nil,
		CustomParamEnabled:   false,
		SortParams:           nil,
		PageParams:           nil,
		OrderParams:          nil,
		SizeParams:           nil,
		FilterParams:         nil,
		FieldsParams:         nil,
		FieldSelectorEnabled: false,
		CacheAdapter:         nil,
		JSONMarshal:          nil,
		JSONUnmarshal:        nil,
		ErrorEnabled:         true,
	}
}

func (cfg *apiConfig) ServerAddr() string {
	return fmt.Sprintf("%s:%s", os.Getenv("APP.HOST"), os.Getenv("APP.PORT"))
}

func (cfg *apiConfig) LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("failed to load .env")
	}
	log.Println("failed to load .env")
}

func (cfg *apiConfig) DBConfig() *gorm.Config {
	return &gorm.Config{
		SkipDefaultTransaction:                   false,
		NamingStrategy:                           nil,
		FullSaveAssociations:                     false,
		Logger:                                   logger.Default.LogMode(logger.Info),
		NowFunc:                                  nil,
		DryRun:                                   false,
		PrepareStmt:                              false,
		DisableAutomaticPing:                     false,
		DisableForeignKeyConstraintWhenMigrating: false,
		IgnoreRelationshipsWhenMigrating:         false,
		DisableNestedTransaction:                 false,
		AllowGlobalUpdate:                        false,
		QueryFields:                              false,
		CreateBatchSize:                          0,
		TranslateError:                           true,
		ClauseBuilders:                           nil,
		ConnPool:                                 nil,
		Dialector:                                nil,
		Plugins:                                  nil,
	}
}
func (cfg *apiConfig) GetSentryConfig() sentry.ClientOptions {
	sentrySyncTransport := sentry.NewHTTPSyncTransport()
	sentrySyncTransport.Timeout = time.Second * 3

	return sentry.ClientOptions{
		Dsn:              os.Getenv("SENTRY.DSN"),
		TracesSampleRate: 1.0,
		BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			if hint.Context != nil {
				if req, ok := hint.Context.Value(sentry.RequestContextKey).(*http.Request); ok {
					// You have access to the original Request here
					log.Println(req.URL.String())
				}
			}

			return event
		},
		Debug:            true,
		AttachStacktrace: true,
		ServerName:       os.Getenv("APP.NAME"),
		Environment:      os.Getenv("APP.ENV"),
		Transport:        sentrySyncTransport,
	}

}

func New() ApiConfig {
	return &apiConfig{}
}
