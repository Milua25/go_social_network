package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"time"

	"log/slog"
	"net/http"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/repository/sqlconnect"
	newrouters "github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/routers/new-routers"
	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/pkg/utils"
	"github.com/go-playground/validator/v10"
	"golang.org/x/net/http2"
)

type app struct {
	store       sqlconnect.Storage
	config      config
	tlsConfig   *tls.Config
	middlewares []utils.Middleware
	certConfig  certConfig
	validate    *validator.Validate
}

type config struct {
	addr   string
	env    string
	db     dbConfig
	logger *slog.Logger
}

type dbConfig struct {
	addr         string
	port         string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  string
}

type certConfig struct {
	certFile string
	keyFile  string
}

func (a *app) start() {
	a.config.logger.Info(fmt.Sprintf("Starting server... on http://localhost%s", a.config.addr))

	//middlewareMux := utils.ApplyMiddlewares(routers.MountHandlers(a.store), a.middlewares...)

	//changing mux handler
	middlewareMux := utils.ApplyMiddlewares(newrouters.NewRouter(a.store, a.validate, a.config.logger), a.middlewares...)

	// create a custom HTTP server
	server := &http.Server{
		Addr:         a.config.addr,
		TLSConfig:    a.tlsConfig,
		Handler:      middlewareMux,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  15 * time.Second,
		ErrorLog:     slog.NewLogLogger(a.config.logger.Handler(), slog.LevelError)}

	err := http2.ConfigureServer(server, &http2.Server{})
	if err != nil {
		a.config.logger.Error("http2 configure server failed", "error", err)
		log.Fatalln(err)
	}
	err = server.ListenAndServeTLS(a.certConfig.certFile, a.certConfig.keyFile)
	if err != nil && err != http.ErrServerClosed {
		a.config.logger.Error("server listen failed", "error", err)
		log.Fatalln(err)
	}
}
