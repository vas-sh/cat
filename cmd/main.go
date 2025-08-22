package main

import (
	"log"
	"net/http"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/vas-sh/cat/docs"
	_ "github.com/vas-sh/cat/docs"
	"github.com/vas-sh/cat/internal/breedclient"
	"github.com/vas-sh/cat/internal/config"
	"github.com/vas-sh/cat/internal/db"
	"github.com/vas-sh/cat/internal/handlers"
	"github.com/vas-sh/cat/internal/handlers/cathandlers"
	"github.com/vas-sh/cat/internal/handlers/missionhandlers"
	"github.com/vas-sh/cat/internal/repo/catrepo"
	"github.com/vas-sh/cat/internal/repo/missionrepo"
	"github.com/vas-sh/cat/internal/service/cat"
	"github.com/vas-sh/cat/internal/service/mission"
)

func main() {
	cfg := config.Config
	databace, err := db.New(cfg.DB)
	if err != nil {
		panic(err)
	}
	sqlDB, err := databace.DB()
	if err != nil {
		panic(err)
	}
	defer func() {
		err := sqlDB.Close()
		if err != nil {
			log.Println(err)
		}
	}()
	databace = databace.Debug()
	err = db.Migrate(databace)
	if err != nil {
		panic(err)
	}

	catRepo := catrepo.New(databace)
	missionRepo := missionrepo.New(databace)

	breedClient := breedclient.New(&http.Client{}, cfg.CatRootUrl)

	catSrv := cat.New(catRepo, breedClient)
	missionSrv := mission.New(missionRepo)

	server := handlers.New()
	router := server.Router()
	apiRouter := router.Group("/api/")

	cathandlers.New(catSrv).Register(apiRouter)
	missionhandlers.New(missionSrv).Register(apiRouter)

	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/api/"
	docs.SwaggerInfo.Schemes = []string{"http"}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	err = server.Run()
	if err != nil {
		panic(err)
	}
}
