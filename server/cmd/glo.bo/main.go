package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/SelecaoGlobocom/reynaldo-silva/server"
	"github.com/SelecaoGlobocom/reynaldo-silva/server/http"
	"github.com/SelecaoGlobocom/reynaldo-silva/server/settings"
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

func main() {
	router := http.NewRouter(appConfig.CORS.AllowedOrigins)
	httpServer := server.NewServer(router, appConfig.Server.Port, appConfig.Server.ReadTimeout, appConfig.Server.WriteTimeout)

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
