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
	addr string
	env  string
	db   dbConfig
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
	slog.Info(fmt.Sprintf("Starting server... on http://localhost%s", a.config.addr))

	//middlewareMux := utils.ApplyMiddlewares(routers.MountHandlers(a.store), a.middlewares...)

	//changing mux handler
	middlewareMux := utils.ApplyMiddlewares(newrouters.NewRouter(a.store, a.validate), a.middlewares...)

	// create a custom HTTP server
	server := &http.Server{
		Addr:         a.config.addr,
		TLSConfig:    a.tlsConfig,
		Handler:      middlewareMux,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	err := http2.ConfigureServer(server, &http2.Server{})
	if err != nil {
		log.Fatalln(err)
	}
	err = server.ListenAndServeTLS(a.certConfig.certFile, a.certConfig.keyFile)
	if err != nil {
		log.Fatalln(err)
	}
}
