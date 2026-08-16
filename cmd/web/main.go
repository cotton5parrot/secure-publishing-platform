package main

import (
	"context"
	"errors"
	"github.com/example/secure-publishing-platform/internal/articles"
	"github.com/example/secure-publishing-platform/internal/pages"
	"github.com/example/secure-publishing-platform/routes/app_routes"
	"github.com/example/secure-publishing-platform/routes/health_routes"
	"github.com/example/secure-publishing-platform/utils"
	"go.uber.org/zap"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	// Initiate logger instance
	utils.LogInit()

	err := articles.LoadArticles()
	if err != nil {
		utils.Logger.Fatal("failed to load articles", zap.Error(err))
	}

	err = pages.LoadPages()
	if err != nil {
		utils.Logger.Fatal("failed to load pages", zap.Error(err))
	}

	// Generate router
	router := utils.GenerateRouter()

	// Create server
	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// Initialise routes
	health_routes.Init(router)
	app_routes.Init(router)

	// Start server in a go routine to allow graceful shut down
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			utils.Logger.Fatal("failed to start server ...", zap.Error(err))
		}
	}()
	utils.Logger.Info("server started, listening on :8080 ... ")

	// Wait for SIGTERM (k8s or termination) of SIGINT (ctrl+c locally) signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	utils.Logger.Info("server shutdown ...")

	// Create a context with timeout for the shutdown process
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		utils.Logger.Fatal("server shutdown failed ...", zap.Error(err))
	} else {
		utils.Logger.Info("server shutdown success ...")
	}
}
