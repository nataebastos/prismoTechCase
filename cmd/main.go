package main

import (
	"fmt"
	"net/http"
	"os"
	_ "prismoTechCase/docs"
	"prismoTechCase/internal/handler"
	"prismoTechCase/internal/repo"
	"prismoTechCase/migrations"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/samber/do/v2"
	"github.com/swaggo/http-swagger/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	autosdk "go.opentelemetry.io/auto/sdk"
	"go.opentelemetry.io/otel"
)

//go:generate swag init -d .. -g cmd/main.go -o ../docs

//	@title			Prismo Tech Case API
//	@version		1.0
//	@description	API for managing accounts and transactions

//	@license.name	GNU General Public License v3.0
//	@license.url	https://github.com/nataneb32/prismoTechCase/blob/main/LICENSE

//	@host		localhost:8080
//	@BasePath	/

func main() {
	if os.Getenv("RUN_MIGRATE") != "" {
		runMigrate()
	}

	tp := autosdk.TracerProvider()
	otel.SetTracerProvider(tp)

	injector := do.New()

	do.Provide(injector, func(i do.Injector) (*gorm.DB, error) {
		return gorm.Open(postgres.Open(os.Getenv("POSTGRES_URL")), &gorm.Config{})
	})
	do.Provide(injector, repo.NewAccountRepoGorm)
	do.Provide(injector, repo.NewTransactionRepoGorm)
	do.Provide(injector, handler.NewTransactionHandlers)
	do.Provide(injector, handler.NewAccountHandlers)

	accountHandlers := do.MustInvoke[*handler.AccountHandlers](injector)
	transactionHandlers := do.MustInvoke[*handler.TransactionHandlers](injector)

	accountHandlers.Register(http.DefaultServeMux)
	transactionHandlers.Register(http.DefaultServeMux)

	http.HandleFunc("/swagger/", httpSwagger.Handler())

	http.ListenAndServe(fmt.Sprintf(":%s", os.Getenv("APP_PORT")), nil)
}

func runMigrate() {
	d, err := iofs.New(migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", d, os.Getenv("POSTGRES_URL"))
	if err != nil {
		panic(err)
	}

	m.Up()
}
