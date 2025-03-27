package main

import (
	"context"
	"github.com/SelecaoGlobocom/reynaldo-silva/cache"
	client "github.com/SelecaoGlobocom/reynaldo-silva/client"
	"github.com/SelecaoGlobocom/reynaldo-silva/handlers"
	"github.com/SelecaoGlobocom/reynaldo-silva/repository"
	"github.com/SelecaoGlobocom/reynaldo-silva/services"
	"github.com/SelecaoGlobocom/reynaldo-silva/utils"
	"github.com/bwmarrin/snowflake"
	"os"
	"os/signal"
	"syscall"

	"github.com/SelecaoGlobocom/reynaldo-silva"
	"github.com/SelecaoGlobocom/reynaldo-silva/http"

	_ "github.com/SelecaoGlobocom/reynaldo-silva/cmd/glo.bo/docs"
	"github.com/SelecaoGlobocom/reynaldo-silva/settings"
	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var appConfig settings.Settings

func init() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	if err := envconfig.Process("", &appConfig); err != nil {
		log.Fatal().Err(err).Msg("Failed to load environment variables")
	}
}

// @title           GLO.BO API Encurtador de URLs
// @version         1.0
// @description     Documentação da API de Encurtador de URLs.
// @host            localhost
// @BasePath        /api
func main() {
	postgresClient, err := client.NewPostgresClient(appConfig.Postgres.DSN)

	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to the Postgres instance")
	}

	defer func() {
		if err = client.DisconnectPostgresClient(postgresClient); err != nil {
			log.Fatal().Err(err).Msg("failed to disconnect to the Postgres instance")
		}
	}()

	snowflakeNode, err := snowflake.NewNode(1)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize snowflake node")
	}

	snowFlakeIDGenerator := utils.NewSnowflakeGenerator(snowflakeNode)
	base62Encryptor := utils.NewBase62Encryptor()

	redisCache := cache.NewCache(appConfig.Redis.RedisAddr)
	entryRepository := repository.NewEntry(postgresClient)
	entryServices := services.NewService(entryRepository, snowFlakeIDGenerator, base62Encryptor, redisCache, appConfig.Redis.CacheThreshold, appConfig.Redis.CacheTTL)
	entryHandlers := handlers.NewHandler(entryServices)
	entryRouter := http.NewRouter(appConfig.Router.Context, appConfig.CORS.AllowedOrigins, entryHandlers)
	httpServer := server.NewServer(entryRouter, appConfig.Server.Port, appConfig.Server.ReadTimeout, appConfig.Server.WriteTimeout)

	go func() {
		log.Info().Uint("port", appConfig.Server.Port).Msg("Server is running")

		if err := httpServer.ListenAndServe(); err != nil {
			log.Fatal().Err(err).Msg("Server failed to start")
		}
	}()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)

	<-shutdownSignal
	log.Info().Msg("Shutting down server...")

	if err := httpServer.Shutdown(context.Background()); err != nil {
		log.Fatal().Err(err).Msg("Error shutting down server")
	}

	log.Info().Msg("Server shutdown completed")
}
